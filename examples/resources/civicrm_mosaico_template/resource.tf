# html, metadata and content are exported from a template built in the editor
resource "civicrm_mosaico_template" "newsletter" {
  title    = "Newsletter"
  base     = "versafix-1"
  html     = file("${path.module}/newsletter.html")
  metadata = file("${path.module}/newsletter.metadata.json")
  content  = file("${path.module}/newsletter.content.json")
}
