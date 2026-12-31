data "metorial_skill" "code_review" {
  slug = "code-review-x7k2p"
}

resource "metorial_skill_plugin" "reviews" {
  name = "Reviews"
}

resource "metorial_skill_plugin_skill" "code_review" {
  skill_plugin_id = metorial_skill_plugin.reviews.id
  skill_id        = data.metorial_skill.code_review.id
}
