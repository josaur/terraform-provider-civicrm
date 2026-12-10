---
page_title: "civicrm_mosaico_template Resource - CiviCRM"
subcategory: ""
description: |-
  Manages a template of the Mosaico extension.
---

# civicrm_mosaico_template (Resource)

Manages a template of the [Mosaico](https://lab.civicrm.org/extensions/mosaico) email template builder. The extension `uk.co.vedaconsulting.mosaico` must be installed.

Templates are stored in the database, so no file access to the server is needed. Base templates (such as `versafix-1`) are files on the server and cannot be managed here, and neither can image uploads. Link images by URL.

A Mosaico template is used for CiviMail mailings. It is not a message template; use [`civicrm_message_template`](message_template.md) for those.

## Creating the content

CiviCRM stores `html`, `metadata` and `content` as given and does not generate the HTML. Build the template once in the Mosaico editor, then read the three values through the API:

```shell
cv api4 MosaicoTemplate.get +w 'title=Newsletter' +s title,base,html,metadata,content
```

## Example Usage

```terraform
# html, metadata and content are exported from a template built in the editor
resource "civicrm_mosaico_template" "newsletter" {
  title    = "Newsletter"
  base     = "versafix-1"
  html     = file("${path.module}/newsletter.html")
  metadata = file("${path.module}/newsletter.metadata.json")
  content  = file("${path.module}/newsletter.content.json")
}
```

## Argument Reference

### Required

- `title` (String) Title of the template.
- `base` (String) Name of an installed base template, e.g. `versafix-1`.
- `html` (String) Rendered HTML of the template.
- `metadata` (String) Editor metadata as a JSON object.
- `content` (String) Editor content as a JSON object.

### Optional

- `category_id` (Number) Value of the template category.
- `domain_id` (Number) Domain of the template. Default: the current domain.

Saving the template in the Mosaico editor changes these values, and the next apply restores the configured ones.

## Attributes Reference

- `id` (Number) The unique identifier of the template.

## Import

```shell
terraform import civicrm_mosaico_template.example 1
```
