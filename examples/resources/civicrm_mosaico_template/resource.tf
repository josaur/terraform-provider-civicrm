variable "civicrm_url" {
  description = "Public URL of your CiviCRM, without trailing slash."
  type        = string
  default     = "https://civicrm.example.org"
}

# The three default.* files were exported from the Mosaico editor: a versafix-1
# template with a logo block, a section title and a text block.
resource "civicrm_mosaico_template" "default" {
  title    = "Default"
  base     = "versafix-1"
  html     = replace(file("${path.module}/default.html"), "__CIVICRM_URL__", var.civicrm_url)
  metadata = file("${path.module}/default.metadata.json")
  content  = file("${path.module}/default.content.json")
}
