resource "civicrm_financial_type" "course_fee" {
  name          = "course_fee"
  label         = "Course fee"
  description   = "Fees for courses"
  is_deductible = false
}
