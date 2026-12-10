# Create a group for volunteers
resource "civicrm_group" "volunteers" {
  name        = "volunteers"
  title       = "Volunteers"
  description = "Active volunteers in the organization"
  is_active   = true
  visibility  = "User and User Admin Only"
  group_type  = ["Access Control"]
}

# Smart group: members are defined by a saved search
resource "civicrm_saved_search" "individuals" {
  name       = "all_individuals"
  label      = "All Individuals"
  api_entity = "Contact"
  api_params = jsonencode({
    version = 4
    select  = ["id"]
    where   = [["contact_type", "=", "Individual"]]
  })
}

resource "civicrm_group" "individuals" {
  name            = "individuals"
  title           = "Individuals"
  saved_search_id = civicrm_saved_search.individuals.id
}
