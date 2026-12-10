# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Fixed
- **`civicrm_custom_group` / `civicrm_custom_field`**: `weight` no longer defaults to `1`. CiviCRM assigns it when unset, which previously caused "inconsistent result after apply" or a permanent diff (#14).
- **`civicrm_search_display`**: `entity` displays no longer fail with "inconsistent result after apply" on newer CiviCRM versions, which add `data_mode`, `primaryKey` and `columns[].index` to the settings (#11).
- **`civicrm_custom_field`**: `data_type` and `html_type` are now validated at plan time. An invalid `data_type` could leave a field without a database column on CiviCRM 6.6, breaking every view of the extended entity (#15). Values that older docs listed but CiviCRM no longer knows (`Multi-Select`, `AdvMulti-Select`, `Select State/Province`, `Select Country`, `EntityRef`) are now rejected.
- **`civicrm_civirules_rule_action` / `civicrm_civirules_rule_condition`**: `action_params` and `condition_params` were encoded twice on CiviRules versions that serialize these fields themselves, failing with "inconsistent result after apply" and leaving unusable records. Affected records are repaired by the next apply.
- **`civicrm_civirules_rule`**: `trigger_params` now accepts JSON as documented. PHP-serialized strings keep working. The data source returns JSON.

### Added
- **`civicrm_setting`**, **`civicrm_financial_type`**, **`civicrm_group_contact`**.
- **`data.civicrm_user_contact`**: find the contact of a CMS user account.
- Data sources **`civicrm_custom_group`**, **`civicrm_custom_field`**, **`civicrm_option_value`**, **`civicrm_tag`**, **`civicrm_financial_type`**: look up records by name instead of hard-coding IDs.
- **`civicrm_profile`** and **`civicrm_profile_field`**: manage profiles.
- **`civicrm_dedupe_rule_group`** and **`civicrm_dedupe_rule`**: manage dedupe rules.
- **`civicrm_scheduled_reminder`**: manage scheduled reminders.
- **`civicrm_contact_layout`**: manage Contact Layout Editor layouts.
- **`civicrm_form_processor`**, **`civicrm_form_processor_input`** and **`civicrm_form_processor_action`**.
- **`civicrm_afform`**: manage FormBuilder forms.
- **`civicrm_location_type`**, **`civicrm_word_replacement`**, **`civicrm_job`**.
- **`civicrm_mosaico_template`**: tested default payload (exported from the Mosaico editor) as example and documentation of the format.
- **`civicrm_group`**: `saved_search_id` to manage smart groups. Also exported by the data source.
- **`data.civicrm_option_group`**: look up an option group by name.
- **`civicrm_eck_entity_type`** and **`civicrm_eck_subtype`**: manage entity types of the Entity Construction Kit extension (#16).
- **`civicrm_mosaico_template`**: manage templates of the Mosaico extension.
- **`civicrm_civioffice_document_editor`**: resource and data source for CiviOffice document editors.
- Documentation for publishing and using the provider
- PUBLISHING.md with detailed instructions for maintainers
- terraform-registry-manifest.json for Terraform Registry compatibility
- CHANGELOG.md for tracking releases

### Changed
- Updated module path from `github.com/example/terraform-provider-civicrm` to `github.com/josaur/terraform-provider-civicrm`
- Updated provider source from `registry.terraform.io/example/civicrm` to `josaur/civicrm`
- Improved README with clear instructions for using the provider from GitHub releases
- Updated all examples to use the correct provider source
- **`civicrm_acl`**: `priority` is now a read-only computed attribute. CiviCRM manages ACL priorities via an internal weight system that cannot be controlled through the API — any value sent was silently ignored and a new value assigned, causing "inconsistent result after apply" errors on update. Remove `priority = ...` from existing `civicrm_acl` resource blocks before upgrading.

## [0.1.0] - Initial Release (Planned)

### Added
- CiviCRM Group resource and data source
- CiviCRM ACL Role resource and data source
- CiviCRM ACL resource and data source
- CiviCRM ACL Entity Role resource and data source
- API v4 client for CiviCRM integration
- Comprehensive documentation and examples
- GitHub Actions workflow for automated releases
- GoReleaser configuration for multi-platform builds

[Unreleased]: https://github.com/josaur/terraform-provider-civicrm/compare/main...HEAD
