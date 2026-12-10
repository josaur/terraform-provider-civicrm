---
page_title: "civicrm_civioffice_document_editor Data Source - CiviCRM"
subcategory: ""
description: |-
  Fetches a CiviOffice document editor by ID or name.
---

# civicrm_civioffice_document_editor (Data Source)

Fetches a CiviOffice document editor by ID or name. Names are not unique in CiviOffice; the lookup fails if more than one editor matches.

## Example Usage

```terraform
data "civicrm_civioffice_document_editor" "collabora" {
  name = "Collabora Online"
}
```

## Argument Reference

At least one of `id` or `name` must be specified.

- `id` (Number, Optional) ID of the editor.
- `name` (String, Optional) Name of the editor.

## Attributes Reference

- `type` (String) Editor type.
- `is_active` (Boolean) Whether the editor is active.
- `file_extensions` (List of String) File extensions the editor handles.
- `type_config` (String) Type specific configuration as JSON.
