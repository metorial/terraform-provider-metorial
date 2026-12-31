data "metorial_skill" "code_review" {
  slug = "code-review-x7k2p"
}

resource "metorial_skill_group" "engineering" {
  name      = "Engineering"
  skill_ids = [data.metorial_skill.code_review.id]
}
