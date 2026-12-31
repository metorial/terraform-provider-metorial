# Acceptance configs

A resource is tested as soon as there is a folder with its name here, without `metorial_`. No Go code is needed.

| File | What is in it |
| --- | --- |
| `full.tf` | Every attribute of the resource that can be set, as `name = value` lines without a `resource` block. No value may be the default of its attribute. |
| `changed.tf` | The same attributes with other values, changed one after the other from top to bottom. |
| `setup.tf` | Optional: complete blocks for the resources that this one refers to. |
| `minimal.tf` | Optional: what the second test creates, if the required attributes of `full.tf` aren't enough or not valid alone. |
| `variant-<name>.tf` | Optional: attributes that can't be together with those in `full.tf`. Same form as `full.tf`. |

- `${var.run}` is a random text for names that have to be unique, `${var.folder}` the path of the folder.
- `${var.secret}` is a random value for secrets. The test fails if it shows up in a state or a plan.
- Any other `var.some_thing` comes from the environment variable `METORIAL_ACC_SOME_THING`. That is for things
  Terraform can't create. Without it, the test is skipped and says so.
- The resource itself is `metorial_<name>.test`.
- If one attribute needs another one, put it further down: values are cleared from bottom to top.
- Values in `changed.tf` that are only valid together get `# with the next line` behind all but the last one.
- `# stays` behind a value in `full.tf` means that there is no other valid value to change it to.
- An attribute whose change replaces the resource belongs at the end of `changed.tf`.

`go test ./internal/acceptance -run TestCases` checks without an API that nothing is missing.

`cases/data/<name>.tf` tests a data source: a complete config that finds the same thing in every way, in blocks with
the name of the attribute it is found by.

Each folder is run like this, with an empty plan expected after each step:

1. Create with everything in `full.tf`.
2. Change one attribute at a time to its value in `changed.tf`. The plan has to update, or replace where the spec says so.
3. Import, and compare it with the state.
4. Go back to `full.tf`, then remove the optional attributes one at a time.
5. Delete the resource through the API. The next plan has to create it again.
6. Destroy, and ask the API whether it is gone.

A second test creates the resource with only the required attributes, imports it and then sets everything. Each
variant is created, imported and destroyed.
