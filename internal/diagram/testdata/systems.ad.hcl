# Fixture for the systems engineering diagrams. It holds two levels, a decoupled
# scope, a coupled scope with a coupling record, a decision with two candidates,
# criteria allocations, all scenario kinds, and modules with a dependency cycle.
design "dispatch" {
  boundary = "Take emergency calls and send vehicles. The radio network is outside the boundary."
}

stakeholder "dispatcher" {
  role = "Person who takes calls and sends vehicles."
}

need "fast_response" {
  statement   = "A vehicle reaches each caller quickly."
  stakeholder = stakeholder.dispatcher
}

need "daily_review" {
  statement   = "The team reviews each day of work."
  stakeholder = stakeholder.dispatcher
}

constraint "budget" {
  kind      = "cost"
  statement = "Use the existing servers."
}

workload "weekday" {
  description = "Calls on a normal weekday."
}

context "normal" {
  description = "Normal operation."
  workload    = workload.weekday
}

state "call_record" {
  description = "The data of one call."
}

state "fleet" {
  description = "The position and load of each vehicle."
}

fr "intake" {
  need      = [need.fast_response]
  statement = "Record each call."
  criterion "usable" {
    statement = "A dispatcher can record a call without training."
  }
}

fr "route" {
  need       = [need.fast_response]
  statement  = "Send a vehicle to each call."
  bounded_by = [constraint.budget]
  criterion "eta" {
    metric = "p95 arrival time"
    op     = "<="
    value  = 15
    unit   = "minutes"
  }
}

fr "report" {
  need      = [need.daily_review]
  statement = "Report the work of each day."
  criterion "daily" {
    metric = "report published each day"
    op     = "=="
    value  = true
  }
}

dp "intake_form" {
  controls       = [fr.intake]
  responsibility = "A call form with address lookup."
  decision       = "selected"
}

dp "route_engine" {
  controls       = [fr.route]
  responsibility = "A routing engine that plans and balances."
  decision       = "selected"
  bounded_by     = [constraint.budget]
}

dp "report_job" {
  controls       = [fr.report]
  responsibility = "A nightly batch job that writes the report."
  decision       = "selected"
  reads_state    = [state.fleet]
}

dp "report_stream" {
  controls       = [fr.report]
  responsibility = "A stream that updates the report all day."
  decision       = "proposed"
  why            = "Needs new servers."
}

dp "report_manual" {
  controls       = [fr.report]
  responsibility = "A person writes the report by hand."
  decision       = "rejected"
  why            = "Too slow."
}

fr "capture_call" {
  parent    = dp.intake_form
  statement = "Capture the call details."
  criterion "capture_time" {
    metric         = "time to capture a call"
    op             = "<="
    value          = 60
    unit           = "s"
    allocated_from = fr.intake.criterion.usable
  }
}

fr "validate_address" {
  parent    = dp.intake_form
  statement = "Check the address of the call."
  criterion "valid_rate" {
    metric = "share of valid addresses"
    op     = ">="
    value  = 0.99
  }
}

dp "call_form" {
  controls       = [fr.capture_call]
  responsibility = "Form fields for the call."
  decision       = "selected"
  owns_state     = [state.call_record]
}

dp "address_check" {
  controls       = [fr.validate_address]
  responsibility = "Address lookup against the map."
  decision       = "selected"
  owns_state     = []
  reads_state    = [state.call_record]
}

fr "plan_route" {
  parent    = dp.route_engine
  statement = "Plan the route of the vehicle."
  criterion "plan_time" {
    metric         = "p95 planning time"
    op             = "<="
    value          = 5
    unit           = "s"
    allocated_from = fr.route.criterion.eta
  }
}

fr "balance_load" {
  parent    = dp.route_engine
  statement = "Spread the calls across vehicles."
  criterion "spread" {
    metric         = "calls for the busiest vehicle"
    op             = "<="
    value          = 8
    allocated_from = fr.route.criterion.eta
  }
}

dp "route_solver" {
  controls       = [fr.plan_route]
  responsibility = "A shortest-path solver."
  decision       = "selected"
  owns_state     = []
  reads_state    = [state.call_record, state.fleet]
}

dp "load_balancer" {
  controls       = [fr.balance_load]
  responsibility = "A rule that assigns the call to the least busy vehicle."
  decision       = "selected"
  owns_state     = [state.fleet]
}

cells "top" {
  scope    = design.dispatch
  unlisted = "none"
  because  = "Each top-level mechanism reads only its own inputs."
}

influence {
  from      = [dp.intake_form]
  to        = fr.intake
  effect    = "material"
  mechanism = "The form decides how a call is recorded."
}

influence {
  from      = [dp.route_engine]
  to        = fr.route
  effect    = "material"
  mechanism = "The engine decides which vehicle goes."
}

influence {
  from      = [dp.report_job]
  to        = fr.report
  effect    = "material"
  mechanism = "The job writes the report."
}

influence {
  from      = [dp.report_stream]
  to        = fr.report
  effect    = "material"
  mechanism = "The stream writes the report."
}

influence {
  from      = [dp.intake_form]
  to        = fr.route
  effect    = "material"
  mechanism = "The route starts at the recorded address."
}

influence {
  from      = [dp.call_form]
  to        = fr.capture_call
  effect    = "material"
  mechanism = "The fields decide what is captured."
}

influence {
  from      = [dp.address_check]
  to        = fr.validate_address
  effect    = "material"
  mechanism = "The lookup decides if the address is valid."
}

influence {
  from      = [dp.call_form]
  to        = fr.validate_address
  effect    = "material"
  mechanism = "The lookup reads the address field of the form."
}

influence {
  from    = [dp.address_check]
  to      = fr.capture_call
  effect  = "none"
  because = "The lookup runs after the call is captured."
}

influence {
  from      = [dp.route_solver]
  to        = fr.plan_route
  effect    = "material"
  mechanism = "The solver gives the route."
}

influence {
  from      = [dp.load_balancer]
  to        = fr.balance_load
  effect    = "material"
  mechanism = "The rule picks the vehicle."
}

influence {
  from      = [dp.route_solver]
  to        = fr.balance_load
  effect    = "material"
  mechanism = "A longer route keeps the vehicle busy for longer."
}

influence {
  from      = [dp.load_balancer]
  to        = fr.plan_route
  effect    = "material"
  mechanism = "The chosen vehicle sets the start of the route."
}

influence {
  from      = [dp.report_job]
  to        = fr.capture_call
  effect    = "unknown"
  because   = "Nobody has checked whether the nightly job slows the form."
}

coupling "route_balance" {
  scope           = dp.route_engine
  affects         = [fr.plan_route, fr.balance_load]
  reason          = "The route and the vehicle choice depend on each other."
  residual_risk   = "Planning can take two passes at peak load."
  iteration_bound = 2
  convergence     = "The second pass keeps the vehicle of the first pass."
  stopping        = "Stop after the second pass."
  failure_behavior = "Send the nearest free vehicle."
}

decision "reporting" {
  addresses = [fr.report]
  context   = context.normal
  workload  = workload.weekday
  horizon   = "One month"
  candidate "batch" {
    dps     = [dp.report_job]
    version = "v1"
    information {
      basis    = "measured"
      evidence = [evidence.batch_trial]
    }
  }
  candidate "stream" {
    dps = [dp.report_stream]
    information {
      basis = "unknown"
    }
  }
  selected = "batch"
  why      = "The batch job runs on the existing servers."
}

evidence "batch_trial" {
  basis             = "measured"
  event             = "The report is published by 06:00."
  scenario          = scenario.daily_report
  candidate         = decision.reporting.candidate.batch
  version           = "v1"
  context           = context.normal
  workload          = workload.weekday
  horizon           = "One month"
  dependence        = "joint"
  sampling          = "Each day of one month."
  trials            = 30
  failures          = 0
  confidence_method = "wilson"
  confidence        = 0.95
}

pv "form_ui" {
  realizes = [dp.call_form]
  kind     = "screen"
}

pv "solver_lib" {
  realizes = [dp.route_solver]
  kind     = "library"
}

module "dispatch_core" {
  contains = [module.intake, module.address, module.routing]
}

module "intake" {
  realizes         = [dp.call_form]
  inputs           = ["Caller details."]
  outputs          = ["A call record."]
  owns_state       = [state.call_record]
  invariants       = ["Each call has one record."]
  failure_behavior = "Keep the draft and warn the dispatcher."
}

module "address" {
  realizes     = [dp.address_check]
  inputs       = ["A call record."]
  outputs      = ["A checked address."]
  dependencies = [module.routing]
}

module "routing" {
  realizes         = [dp.route_solver]
  inputs           = ["A checked address."]
  outputs          = ["A route."]
  dependencies     = [module.address]
  invariants       = ["Each call gets one route."]
  failure_behavior = "Send the nearest free vehicle."
}

module "reports" {
  realizes         = [dp.report_job]
  inputs           = ["The calls of one day."]
  outputs          = ["A daily report."]
  dependencies     = []
  invariants       = []
  failure_behavior = "Publish the report late."
}

scenario "take_call" {
  kind     = "operational"
  verifies = [fr.capture_call.criterion.capture_time]
  steps    = ["Take a call.", "Measure the time to capture it."]
}

scenario "plan_peak" {
  kind     = "operational"
  verifies = [fr.plan_route.criterion.plan_time, fr.balance_load.criterion.spread]
  steps    = ["Plan routes at peak load."]
}

scenario "solver_timeout" {
  kind     = "failure"
  verifies = [fr.plan_route.criterion.plan_time]
  steps    = ["Stop the solver.", "Expect the nearest free vehicle."]
}

scenario "change_solver" {
  kind              = "change"
  verifies          = [fr.plan_route.criterion.plan_time]
  vary              = [dp.route_solver]
  expect_affected   = [fr.plan_route]
  expect_unaffected = [fr.balance_load]
}

scenario "daily_report" {
  kind     = "operational"
  verifies = [fr.report.criterion.daily]
  steps    = ["Run the job.", "Check the report at 06:00."]
}

scenario "smoke" {
  kind     = "operational"
  verifies = []
  steps    = ["Open the form."]
}
