---
page_title: "civicrm_civioffice_document_editor Resource - CiviCRM"
subcategory: ""
description: |-
  Manages a document editor of the CiviOffice extension.
---

# civicrm_civioffice_document_editor (Resource)

Manages a document editor of the [CiviOffice](https://github.com/systopia/de.systopia.civioffice) extension. The extension `de.systopia.civioffice` (2.x) must be installed.

CiviOffice renderers, document stores and document templates cannot be managed, because CiviCRM offers no API to write them.

~> **Note:** Saving an editor in the CiviCRM UI removes its file extensions from all other editors. Terraform then shows this as a change to `file_extensions`.

## Example Usage

```terraform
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
```

## Argument Reference

All arguments are required.

- `name` (String) Name of the editor.
- `type` (String) Editor type. Only `cool` (Collabora Online) is supported.
- `is_active` (Boolean) Whether the editor is active.
- `file_extensions` (List of String) File extensions the editor handles.
- `type_config` (String) Type specific configuration as a JSON object. For `cool`:
  - `cool_url`: URL of the Collabora Online server.
  - `wopi_src_hostname`: host name under which Collabora reaches CiviCRM, if it differs from the public one. May be empty.

## Attributes Reference

- `id` (Number) The unique identifier of the editor.

## Import

```shell
terraform import civicrm_civioffice_document_editor.example 1
```
