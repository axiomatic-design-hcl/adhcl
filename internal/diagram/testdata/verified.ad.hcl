design "verified" {
  boundary = "A design whose scenario verifies a criterion only under one workload"
}

need "served" {
  statement = "The outcome that the user needs"
}

workload "first" {
  description = "The workload that the first context assumes"
}

workload "second" {
  description = "The workload that only the second context assumes"
}

context "first" {
  description = "Assess the first workload"
  workload    = workload.first
}

context "second" {
  description = "Assess the second workload"
  workload    = workload.second
}

fr "x" {
  need      = [need.served]
  statement = "Requirement with two criteria"
  criterion "checked" {
    statement = "The criterion that a scenario with steps verifies"
  }
  criterion "unchecked" {
    statement = "The criterion that a scenario without steps names"
  }
}

dp "x" {
  controls       = [fr.x]
  responsibility = "Mechanism for the requirement"
  decision       = "selected"
}

influence {
  from      = [dp.x]
  to        = fr.x
  effect    = "material"
  mechanism = "The mechanism sets the requirement"
}

scenario "under_second" {
  kind     = "failure"
  verifies = [fr.x.criterion.checked]
  vary     = [dp.x]
  under    = workload.second
  steps    = ["Run the second workload", "Require the criterion"]
}

scenario "no_steps" {
  kind     = "failure"
  verifies = [fr.x.criterion.unchecked]
  vary     = [dp.x]
  steps    = []
}
