resource "civicrm_civioffice_document_editor" "collabora" {
  name            = "Collabora Online"
  type            = "cool"
  is_active       = true
  file_extensions = ["docx", "odt"]
  type_config = jsonencode({
    cool_url          = "https://collabora.example.org"
    wopi_src_hostname = ""
  })
}
