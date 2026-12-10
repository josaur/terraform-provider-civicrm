# The user is managed by the josaur/drupal provider.
resource "drupal_user" "reporting" {
  name = "svc-reporting"
  mail = "svc-reporting@example.org"
}

data "civicrm_user_contact" "reporting" {
  uf_id = drupal_user.reporting.uid
}

resource "civicrm_group" "api_readers" {
  name  = "api_readers"
  title = "API readers"
}

resource "civicrm_group_contact" "reporting" {
  group_id   = civicrm_group.api_readers.id
  contact_id = data.civicrm_user_contact.reporting.contact_id
}
