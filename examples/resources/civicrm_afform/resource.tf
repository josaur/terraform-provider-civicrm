# A public form that creates an individual
resource "civicrm_afform" "signup" {
  name         = "afformVolunteerSignup"
  title        = "Volunteer Sign-up"
  server_route = "civicrm/volunteer-signup"
  permission   = ["*always allow*"]
  is_public    = true

  layout = <<-EOT
    <af-form ctrl="afform">
      <af-entity data="{contact_type: 'Individual'}" type="Individual" name="Individual1" label="Individual 1" actions="{create: true, update: false}" security="FBAC" />
      <fieldset af-fieldset="Individual1" class="af-container">
        <af-field name="first_name" />
        <af-field name="last_name" />
      </fieldset>
      <button class="af-button btn btn-primary" ng-click="afform.submit()">Submit</button>
    </af-form>
  EOT
}
