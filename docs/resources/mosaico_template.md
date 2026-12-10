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

## Example Usage

```terraform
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
```

The files it reads are in [`examples/resources/civicrm_mosaico_template/`](https://github.com/josaur/terraform-provider-civicrm/tree/main/examples/resources/civicrm_mosaico_template). They are a working default that you can copy and adapt.

## Payload format

CiviCRM stores the three values as given. It does not generate `html` from `content`, so the two have to match: `html` is what gets sent, `content` is what the editor opens.

### `metadata`

```json
{
  "template": "ext/uk.co.vedaconsulting.mosaico/packages/mosaico/templates/versafix-1/template-versafix-1.html",
  "name": "No name",
  "created": 1796905720634,
  "editorversion": "0.18.11",
  "templateversion": "1.3.9",
  "changed": 1796905740261
}
```

`template` is the path of the base template, relative to the CiviCRM web root. Adjust it if your installation serves extensions from another directory. The other keys are written by the editor.

### `content`

The block structure of the editor. Shortened:

```json
{
  "type": "template",
  "titleText": "TITLE",
  "preheaderVisible": true,
  "preheaderBlock": { "type": "preheaderBlock", "...": "..." },
  "mainBlocks": {
    "type": "blocks",
    "blocks": [
      { "type": "logoBlock", "...": "..." },
      { "type": "titleBlock2", "...": "..." },
      { "type": "textBlock", "...": "..." }
    ]
  },
  "theme": { "type": "theme", "...": "..." }
}
```

Block types and their keys are defined by the base template.

### `html`

The complete HTML document exported by the editor. In the example, image URLs contain the placeholder `__CIVICRM_URL__`, which `replace()` fills in. `[unsubscribe_link]` and `[show_link]` are Mosaico placeholders for the unsubscribe and "view in browser" links.

## Creating your own content

Build the template once in the Mosaico editor, then read the three values through the API:

```shell
cv api4 MosaicoTemplate.get +w 'title=Newsletter' +s title,base,html,metadata,content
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
