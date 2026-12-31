package runtime

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/diag"

	"github.com/metorial/terraform-provider-metorial/internal/client"
	"github.com/metorial/terraform-provider-metorial/internal/spec"
)

const logLines = 40

// operation runs the calls of one create, update or read.
type operation struct {
	builder
	ctx         context.Context
	client      *client.Client
	title       string
	diagnostics *diag.Diagnostics
	// seen has the fingerprints of the parts in the last read.
	seen map[string]string
}

func (o *operation) request(call *spec.Call, extra map[string]any) (any, error) {
	request, err := o.builder.request(call, extra)
	if err != nil {
		return nil, err
	}
	return o.client.Do(o.ctx, request)
}

// shouldRun says whether a step has something to do.
func (o *operation) shouldRun(step *spec.Step) bool {
	if len(step.When) == 0 {
		return true
	}

	triggered := slices.ContainsFunc(step.When, o.changed)
	switch step.If {
	case "set":
		return triggered && isSet(getPath(o.wanted, step.When[0]))
	case "was_set":
		return triggered && o.prior != nil && isSet(getPath(o.prior, step.When[0]))
	default:
		return triggered
	}
}

type stepResult int

const (
	stepSkipped stepResult = iota
	stepDone
	stepFailed
	// stepUnfinished: the API took it, but what it started didn't end well.
	stepUnfinished
)

// run does one step. `more` has keys for its body that don't come from the spec.
func (o *operation) run(step *spec.Step, waitRead *spec.Call, more ...string) stepResult {
	if !o.shouldRun(step) {
		return stepSkipped
	}

	body, sources, err := o.body(step.Body, step.Send)
	if err != nil {
		o.report(err, sources)
		return stepFailed
	}
	if len(body) == 0 && len(step.Body) > 0 && step.Send == spec.SendChanged {
		return stepSkipped
	}
	for name, node := range step.Body {
		if _, included := body[name]; (node.Added != "" || node.Removed != "") && !included {
			return stepSkipped
		}
	}

	request, err := o.builder.request(&step.Call, nil)
	if err != nil {
		o.report(err, nil)
		return stepFailed
	}
	if step.Body != nil {
		for _, name := range more {
			body[name] = true
		}
		request.Body = body
	}

	response, err := o.client.Do(o.ctx, request)
	if err != nil {
		o.report(err, sources)
		if o.prior == nil && !isSet(o.wanted["id"]) && client.IsUnclear(err) {
			o.diagnostics.AddWarning("It May Exist Anyway", "The request wasn't sent again, because it may have worked although "+
				"there was no answer. Before the next apply, look for the resource in the dashboard. If it is there, import it.")
		}
		return stepFailed
	}
	o.results = append(o.results, response)

	if step.Wait != nil {
		if id := o.newID(); id != "" {
			o.wanted["id"] = id
		}
		if err := o.wait(step.Wait, waitRead); err != nil {
			o.report(err, nil)
			return stepUnfinished
		}
	}
	return stepDone
}

// newID is the ID in the response of a create.
func (o *operation) newID() string {
	if isSet(o.wanted["id"]) || len(o.results) == 0 {
		return ""
	}
	path := "id"
	if attribute := o.attributes["id"]; attribute != nil && attribute.Read.Path != "" {
		path = attribute.Read.Path
	}
	id, _ := resolve(o.results[0], path).(string)
	return id
}

func (o *operation) wait(wait *spec.Wait, fallback *spec.Call) error {
	call := wait.Read
	if call == nil {
		call = fallback
	}
	deadline := time.Now().Add(time.Duration(wait.TimeoutSeconds) * time.Second)

	for {
		response, err := o.request(call, nil)
		if err != nil && !client.IsNotFound(err) {
			return err
		}

		status := resolve(response, wait.Path)
		text := queryText(status)
		if status != nil && slices.Contains(wait.Until, text) {
			return nil
		}
		if status != nil && slices.Contains(wait.Fail, text) {
			return fmt.Errorf("it ended with the status `%s`.%s%s", text, texts(response, wait.Message), o.log(wait.Log))
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("it isn't done after %d seconds, its status is `%s`.%s",
				wait.TimeoutSeconds, text, o.log(wait.Log))
		}
		if err := client.Sleep(o.ctx, o.client.PollInterval); err != nil {
			return fmt.Errorf("stopped while waiting for it to be done: %w", err)
		}
	}
}

// texts lists what a failed wait says about the reason.
func texts(response any, path string) string {
	if path == "" {
		return ""
	}
	value := resolve(response, path)
	list, isList := value.([]any)
	if !isList && value != nil {
		list = []any{value}
	}
	lines := []string{}
	for _, item := range list {
		if text := textOf(item); text != "" {
			lines = append(lines, "- "+text)
		}
	}
	if len(lines) == 0 {
		return ""
	}
	return "\n\n" + strings.Join(lines, "\n")
}

func (o *operation) log(log *spec.WaitLog) string {
	if log == nil {
		return ""
	}

	found, err := o.request(&log.Find, nil)
	if err != nil {
		return " Its log can't be read: " + err.Error()
	}
	items := asList(resolve(found, "items"))
	if len(items) == 0 {
		return ""
	}
	response, err := o.request(&log.Get, map[string]any{"found.id": resolve(items[0], "id")})
	if err != nil {
		return " Its log can't be read: " + err.Error()
	}

	lines := []string{}
	add := func(value any) {
		text := strings.TrimRight(textOf(value), "\n")
		for line := range strings.SplitSeq(text, "\n") {
			// A progress bar writes over itself. Only its last state is of interest.
			line = strings.TrimRight(line, "\r")
			lines = append(lines, line[strings.LastIndex(line, "\r")+1:])
		}
	}
	switch value := resolve(response, log.Path).(type) {
	case nil:
		return ""
	case []any:
		for _, line := range value {
			add(line)
		}
	default:
		add(value)
	}

	if len(lines) == 0 {
		return ""
	}
	heading := "The log:"
	if len(lines) > logLines {
		lines, heading = lines[len(lines)-logLines:], "The end of the log:"
	}
	return "\n\n" + heading + "\n\n" + strings.Join(lines, "\n")
}

// partRuns says whether a part has to be set.
func (o *operation) partRuns(part *spec.Part) bool {
	if !isSet(getPath(o.wanted, part.Attribute)) {
		return false
	}
	return o.changed(part.Attribute) || slices.ContainsFunc(part.After, o.changed)
}

// fetch reads the main response and everything in `reads`.
func fetch(o *operation, read *spec.Call, reads map[string]*spec.ReadCall, response any) (map[string]any, error) {
	if response == nil {
		var err error
		if response, err = o.request(read, nil); err != nil {
			return nil, err
		}
	}

	responses := map[string]any{"": response}
	for _, name := range spec.SortedKeys(reads) {
		call := reads[name]
		if !call.List {
			result, err := o.request(&call.Call, nil)
			if err != nil && !client.IsNotFound(err) {
				return nil, err
			}
			responses[name] = result
			continue
		}

		items, err := o.list(&call.Call)
		if err != nil {
			return nil, err
		}
		responses[name] = object{"items": items}
	}
	return responses, nil
}

func (o *operation) list(call *spec.Call) ([]any, error) {
	request, err := o.builder.request(call, nil)
	if err != nil {
		return nil, err
	}
	items := []any{}
	err = o.client.List(o.ctx, request, func(item any) bool {
		items = append(items, item)
		return true
	})
	return items, err
}

func isGone(gone *spec.Gone, response any) bool {
	if gone == nil {
		return false
	}
	value := resolve(response, gone.Path)
	if gone.Present {
		return value != nil
	}
	text, _ := value.(string)
	return slices.Contains(gone.Values, text)
}

// report turns an error into diagnostics, at the attributes the API complains about if possible.
func (o *operation) report(err error, sources fieldSources) {
	var local *attributeError
	if errors.As(err, &local) {
		o.diagnostics.AddAttributeError(diagnosticPath(o.attributes, local.path), o.title, local.Error())
		return
	}

	var apiError *client.Error
	if errors.As(err, &apiError) {
		rest := false
		for _, field := range apiError.Fields {
			attribute, place := sourceOf(field.Path, sources)
			message := field.Message
			if message == "" {
				message = apiError.Message
			}
			if attribute == "" {
				rest = true
				continue
			}
			if o.isSecret(attribute) {
				message = "The API doesn't accept this value."
			}
			o.diagnostics.AddAttributeError(diagnosticPath(o.attributes, attribute), o.title,
				fmt.Sprintf("`%s`: %s\n\n(%s in the request)", attribute, message, place))
		}
		if len(apiError.Fields) > 0 && !rest {
			return
		}
	}

	detail := err.Error()
	if apiError != nil {
		for _, field := range apiError.Fields {
			if attribute, place := sourceOf(field.Path, sources); attribute == "" {
				detail += fmt.Sprintf("\n\n%s: %s", place, field.Message)
			}
		}
	}
	o.diagnostics.AddError(o.title, detail)
}

func (o *operation) isSecret(dotted string) bool {
	attribute, _ := findAttribute(o.attributes, dotted)
	return attribute != nil && (attribute.WriteOnly != nil || attribute.Sensitive)
}

// sourceOf finds the attribute for a path in the body, or for the closest thing around it.
func sourceOf(path []any, sources fieldSources) (attribute, place string) {
	names := make([]string, len(path))
	for i, name := range path {
		names[i] = queryText(fromJSON(name))
		if number, ok := name.(float64); ok {
			names[i] = fmt.Sprint(int(number))
		}
	}
	place = strings.Join(names, ".")
	for length := len(names); length > 0; length-- {
		if found := sources[strings.Join(names[:length], ".")]; found != "" {
			return found, place
		}
	}
	return "", place
}

func isMissing(err error) bool {
	var apiError *client.Error
	return errors.As(err, &apiError) &&
		(apiError.Status == http.StatusNotFound || apiError.Status == http.StatusGone)
}
