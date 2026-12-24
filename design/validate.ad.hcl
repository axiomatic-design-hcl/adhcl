# Validation branch decomposition (Level 2A: FR2.1-FR2.5 / DP2.1-DP2.5 and
# Level 3A: FR2.1.1-FR2.1.2 / DP2.1.1-DP2.1.2), sibling influence matrices,
# rejected alternatives, decisions, states, and process variables.

# ---------------------------------------------------------------------------
# States owned by validation leaf DPs
# ---------------------------------------------------------------------------

state "parsed_sources" {
  description = "Selected core, manifest, and attachment source bytes with canonical file identities, syntax trees, and positioned parse diagnostics."
  cites       = source.axiomatic_design_doc
}

state "resolved_graph" {
  description = "Immutable typed core model graph, manifest declarations, attachment envelopes, namespaces, and sibling sets."
  cites       = source.axiomatic_design_doc
}

state "active_snapshot" {
  description = "Invocation-local snapshot of active FRs, active DPs, active modules, effective candidate/context/workload/horizon, and applied influences."
  cites       = source.axiomatic_design_doc
}

state "core_assessment" {
  description = "Derived sibling and master matrices, pairings, classifications, design orders, cycles, impacts, expectations, completeness findings, support gaps, and Wilson evidence bounds."
  cites       = source.axiomatic_design_doc
}

state "owner_assessments" {
  description = "Isolated per-owner attachment validation results, provenance records, duplicate-binding checks, and unavailable-input causes."
  cites       = source.axiomatic_design_doc
}

state "composed_validation_result" {
  description = "Composed validate.Result with profile-projected severities, deterministically sorted findings, stage statuses, unresolved causes, the admitted core source bytes, and rendered text report output."
  cites       = source.axiomatic_design_doc
}

# ---------------------------------------------------------------------------
# Level 2A: Children of DP2 (validation_pipeline)
# ---------------------------------------------------------------------------

fr "admit_and_resolve" {
  alias      = "FR2.1"
  parent     = dp.validation_pipeline
  need       = [need.detect_invalid_facts]
  statement  = "Read exactly the selected files, admit restricted native HCL syntax, decode the pinned schema, and resolve the typed graph without silent replacement."
  bounded_by = [constraint.go_native_hcl, constraint.offline_read_only, constraint.pinned_core_v1]
  cites      = source.axiomatic_design_doc

  criterion "lossless_checked_graph" {
    statement      = "Selected core and manifest files pass containment checks, restricted syntax admission, schema decoding, and typed graph resolution while blocking dependent stages on malformed core structure."
    metric         = "valid inputs yield a complete typed graph and malformed syntax, schema, containment, or reference defects emit positioned errors and block dependent stages"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.validate_model.criterion.qualified_validation_report
    origin         = "proposed"
    cites          = source.axiomatic_design_doc
  }
}

fr "select_snapshot" {
  alias      = "FR2.2"
  parent     = dp.validation_pipeline
  need       = [need.qualified_ad_findings]
  statement  = "Select the exact active candidate, context, workload, and applicable records without deleting inactive alternatives or silently inserting missing ancestors."
  bounded_by = [constraint.pinned_core_v1]
  cites      = source.axiomatic_design_doc

  criterion "coherent_snapshot_selection" {
    statement      = "Default or explicit --candidate/--context selection resolves active DPs, ancestor closure, condition inheritance, exclusions, and premise states, rejecting conflicting selections with invalid_selection."
    metric         = "snapshot selection preserves inactive alternatives, rejects missing ancestors or conflicting conditions with invalid_selection, and resolves applicability deterministically"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.validate_model.criterion.qualified_validation_report
    origin         = "proposed"
    cites          = source.axiomatic_design_doc
  }
}

fr "assess_core" {
  alias      = "FR2.3"
  parent     = dp.validation_pipeline
  need       = [need.qualified_ad_findings]
  statement  = "Derive qualified Axiomatic Design conclusions without losing exact facts, unknowns, conflicts, support limits, empirical uncertainty, or refinement obligations."
  bounded_by = [constraint.pinned_core_v1]
  cites      = source.axiomatic_design_doc

  criterion "qualified_core_conclusions" {
    statement      = "Core assessment resolves sparse sibling and master cells, unique bipartite pairings, topological orders, cycles, refinement obligations, completeness checks, support gaps, expectations, and Wilson intervals without masking unknowns."
    metric         = "all core assessment rules match the pinned assessment contract and retain unknowns, conflicts, support gaps, and Wilson uncertainty"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.validate_model.criterion.qualified_validation_report
    origin         = "proposed"
    cites          = source.axiomatic_design_doc
  }
}

fr "assess_attachments" {
  alias      = "FR2.4"
  parent     = dp.validation_pipeline
  need       = [need.detect_invalid_facts, need.qualified_ad_findings]
  statement  = "Assess required manifest extension declarations, attachment envelopes, and owner payloads independently without altering core conclusions."
  bounded_by = [constraint.offline_read_only, constraint.pinned_core_v1]
  cites      = source.axiomatic_design_doc

  criterion "isolated_owner_outcomes" {
    statement      = "Every declared manifest owner is checked against the fixed registry; valid payloads produce isolated owner outcomes (unknown with unavailable_external_input for binding/behavior, valid for html_view), and duplicate bindings or invalid payloads fail the owner stage without altering core scopes."
    metric         = "manifest extensions and attachments produce isolated owner results matching the three pinned owner contracts without mutating core assessment"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.validate_model.criterion.qualified_validation_report
    origin         = "proposed"
    cites          = source.axiomatic_design_doc
  }
}

fr "deliver_validation_report" {
  alias      = "FR2.5"
  parent     = dp.validation_pipeline
  need       = [need.reliable_status_and_locations]
  statement  = "Compose all independent findings and stage statuses, project profile severities, render the deterministic text report, and return the exact exit code including partial or output failure."
  bounded_by = [constraint.pinned_core_v1]
  cites      = source.axiomatic_design_doc

  criterion "faithful_validation_delivery" {
    statement      = "Validation composes core and owner findings in stable file/line/column/code/subject order, maps severities by profile without altering truth, renders the five-section text report to stdout, and exits 0 only when all required stages complete with zero error findings and delivery succeeds."
    metric         = "validation delivery preserves every finding, stage status, unresolved cause, profile severity mapping, and exit code 0/1/2"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.validate_model.criterion.qualified_validation_report
    origin         = "proposed"
    cites          = source.axiomatic_design_doc
  }
}

dp "input_admission" {
  alias          = "DP2.1"
  controls       = [fr.admit_and_resolve]
  responsibility = "Separate physical file/manifest selection and restricted native HCL syntax admission from schema decoding and typed graph resolution."
  decision       = "selected"
  bounded_by     = [constraint.go_native_hcl, constraint.offline_read_only, constraint.pinned_core_v1]
  holds_if       = [assumption.fixed_stage_contracts, assumption.fixed_expression_profile]
  cites          = source.axiomatic_design_doc
}

dp "snapshot_selector" {
  alias          = "DP2.2"
  controls       = [fr.select_snapshot]
  responsibility = "Construct an invocation-local read-only Snapshot over the resolved Graph for the default or requested candidate and context."
  decision       = "selected"
  owns_state     = [state.active_snapshot]
  reads_state    = [state.resolved_graph]
  holds_if       = [assumption.read_only_downstream, assumption.invocation_local_state]
  cites          = source.axiomatic_design_doc
}

dp "core_assessment_engine" {
  alias          = "DP2.3"
  controls       = [fr.assess_core]
  responsibility = "Run one read-only core assessment engine over Snapshot to compute cells, pairings, orders, cycles, master impacts, refinement obligations, profile completeness, support gaps, expectations, and Wilson bounds."
  decision       = "selected"
  owns_state     = [state.core_assessment]
  reads_state    = [state.active_snapshot]
  holds_if       = [assumption.read_only_downstream]
  cites          = source.axiomatic_design_doc
}

dp "local_owner_registry" {
  alias          = "DP2.4"
  controls       = [fr.assess_attachments]
  responsibility = "Evaluate manifest extensions and attachment envelopes against a fixed local registry of three built-in owners (terraform_binding, event_model_link, html_view) with isolated result authority."
  decision       = "selected"
  owns_state     = [state.owner_assessments]
  reads_state    = [state.active_snapshot]
  bounded_by     = [constraint.offline_read_only, constraint.pinned_core_v1]
  holds_if       = [assumption.read_only_downstream]
  cites          = source.axiomatic_design_doc
}

dp "alt_shared_mutable_validator" {
  alias          = "DP2.3_ALT"
  controls       = [fr.assess_core, fr.assess_attachments]
  responsibility = "Share one mutable model object across parsing, core assessment, owner evaluation, and text rendering."
  decision       = "rejected"
  why            = "Rejected because shared mutable state lets owner rules or presentation mutate core facts and violates authority separation."
  cites          = source.axiomatic_design_doc
}

dp "validation_presenter" {
  alias          = "DP2.5"
  controls       = [fr.deliver_validation_report]
  responsibility = "Compose independent core and owner results, apply profile severity projection, sort findings stably, expose the admitted core sources on validate.Result, render the five-section text report, and derive the process exit code."
  decision       = "selected"
  owns_state     = [state.composed_validation_result]
  reads_state    = [state.build_version, state.parsed_sources, state.core_assessment, state.owner_assessments]
  holds_if       = [assumption.read_only_downstream]
  cites          = source.axiomatic_design_doc
}

pv "pv_snapshot_selector" {
  alias    = "PV2.2"
  realizes = [dp.snapshot_selector]
  kind     = "go_package"
  address  = "internal/selection (selection.go, activation.go, conditions.go)"
  cites    = source.axiomatic_design_doc
}

pv "pv_core_assessment_engine" {
  alias    = "PV2.3"
  realizes = [dp.core_assessment_engine]
  kind     = "go_package"
  address  = "internal/assessment (assess.go, types.go, cells.go, classify.go, order.go, hierarchy.go, leaves.go, profile.go, expect.go, candidates.go, evidence_math.go, impact.go, needs.go)"
  cites    = source.axiomatic_design_doc
}

pv "pv_local_owner_registry" {
  alias    = "PV2.4"
  realizes = [dp.local_owner_registry]
  kind     = "go_package"
  address  = "internal/owners (owners.go, registry.go, payloads.go)"
  cites    = source.axiomatic_design_doc
}

pv "pv_validation_presenter" {
  alias    = "PV2.5"
  realizes = [dp.validation_presenter]
  kind     = "go_packages"
  address  = "internal/validate (validate.go, pipeline.go, compose.go, provenance.go, result.go); internal/result; internal/report"
  cites    = source.axiomatic_design_doc
}

decision "validation_state_model" {
  addresses   = [fr.assess_core, fr.assess_attachments]
  context     = context.semantic_changes
  workload    = workload.semantic_changes
  horizon     = "v0.2.x offline CLI releases"
  selected    = "staged_read_only"
  provisional = true
  why         = "Staged read-only ownership prevents owner evaluation or rendering from mutating core facts. Selection is provisional pending empirical reliability evidence."
  cites       = source.axiomatic_design_doc

  candidate "staged_read_only" {
    dps = [dp.core_assessment_engine, dp.local_owner_registry]
    information {
      basis = "unknown"
    }
  }

  candidate "shared_mutable_model" {
    dps = [dp.alt_shared_mutable_validator]
    information {
      basis = "unknown"
    }
  }
}

# Level 2A coupling matrix (FR2.1-FR2.5 x DP2.1-DP2.5) -> decoupled: DP2.1, DP2.2, (DP2.3 || DP2.4), DP2.5

influence {
  from             = [dp.input_admission]
  to               = fr.admit_and_resolve
  effect           = "material"
  mechanism        = "Input selection, syntax admission, decoding, and graph resolution determine accepted identities, values, and positioned errors."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.axiomatic_design_doc
}

influence {
  from             = [dp.snapshot_selector]
  to               = fr.select_snapshot
  effect           = "material"
  mechanism        = "Snapshot selection rules govern candidate membership, ancestor validation, and condition inheritance."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.axiomatic_design_doc
}

influence {
  from             = [dp.core_assessment_engine]
  to               = fr.assess_core
  effect           = "material"
  mechanism        = "Core assessment algorithms determine resolved cells, pairings, classifications, refinement findings, expectations, and Wilson intervals."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.axiomatic_design_doc
}

influence {
  from             = [dp.local_owner_registry]
  to               = fr.assess_attachments
  effect           = "material"
  mechanism        = "The fixed owner registry validates extension contracts, payload schemas, duplicate bindings, and external unknown outcomes."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.axiomatic_design_doc
}

influence {
  from             = [dp.validation_presenter]
  to               = fr.deliver_validation_report
  effect           = "material"
  mechanism        = "Composition, severity projection, deterministic sorting, and text rendering control report completeness and exit codes."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.axiomatic_design_doc
}

# Off-diagonal lower-triangular material effects in Level 2A
influence {
  from             = [dp.input_admission]
  to               = fr.select_snapshot
  effect           = "material"
  mechanism        = "Admission and resolution determine which declared entities, decisions, contexts, and hierarchy links enter snapshot selection."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.axiomatic_design_doc
}

influence {
  from             = [dp.input_admission]
  to               = fr.assess_core
  effect           = "material"
  mechanism        = "Admission determines which typed core entities, influences, criteria, and evidence records reach core assessment."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.axiomatic_design_doc
}

influence {
  from             = [dp.snapshot_selector]
  to               = fr.assess_core
  effect           = "material"
  mechanism        = "Snapshot selection determines active FRs, active DPs, and applicable influences and criteria evaluated by core assessment."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.axiomatic_design_doc
}

influence {
  from             = [dp.input_admission]
  to               = fr.assess_attachments
  effect           = "material"
  mechanism        = "Admission determines which manifest extension declarations, attachment envelopes, and core subjects reach owner assessment."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.axiomatic_design_doc
}

influence {
  from             = [dp.snapshot_selector]
  to               = fr.assess_attachments
  effect           = "material"
  mechanism        = "Snapshot selection determines which attachment subjects (PVs, modules, design) are active and attaches snapshot identity to owner provenance."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.axiomatic_design_doc
}

influence {
  from             = [dp.input_admission]
  to               = fr.deliver_validation_report
  effect           = "material"
  mechanism        = "Input, syntax, schema, and resolution findings and source ranges directly feed composed report output and exit status."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.axiomatic_design_doc
}

influence {
  from             = [dp.snapshot_selector]
  to               = fr.deliver_validation_report
  effect           = "material"
  mechanism        = "Selected candidate, context, workload, and selection errors populate the report header, findings, and blocked stage status."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.axiomatic_design_doc
}

influence {
  from             = [dp.core_assessment_engine]
  to               = fr.deliver_validation_report
  effect           = "material"
  mechanism        = "Core assessment produces the scopes, candidates, core findings, and unresolved causes rendered in the validation report."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.axiomatic_design_doc
}

influence {
  from             = [dp.local_owner_registry]
  to               = fr.deliver_validation_report
  effect           = "material"
  mechanism        = "Owner assessment produces the owner stage statuses, attachment outcomes, and owner findings composed into the validation report."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.axiomatic_design_doc
}

# Off-diagonal justified zeros in Level 2A
influence {
  from     = [dp.snapshot_selector, dp.core_assessment_engine, dp.local_owner_registry, dp.validation_presenter]
  to       = fr.admit_and_resolve
  effect   = "none"
  because  = "Downstream stages consume the immutable decoded graph and findings without modifying file selection, syntax admission, or schema resolution."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream, assumption.fixed_stage_contracts]
  cites    = source.axiomatic_design_doc
}

influence {
  from     = [dp.core_assessment_engine, dp.local_owner_registry, dp.validation_presenter]
  to       = fr.select_snapshot
  effect   = "none"
  because  = "Core assessment, attachment owners, and text presentation receive a read-only Snapshot and cannot alter active membership or condition resolution."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.axiomatic_design_doc
}

influence {
  from     = [dp.local_owner_registry, dp.validation_presenter]
  to       = fr.assess_core
  effect   = "none"
  because  = "Core assessment excludes external binding and behavior outcomes, and the presenter cannot alter completed core findings or matrix cells."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.axiomatic_design_doc
}

influence {
  from     = [dp.core_assessment_engine, dp.validation_presenter]
  to       = fr.assess_attachments
  effect   = "none"
  because  = "Attachment owners receive the resolved graph and snapshot directly rather than rewritten core classifications, and the presenter only renders completed owner results."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.axiomatic_design_doc
}

expect "level2a_validation_decoupled" {
  scope          = dp.validation_pipeline
  classification = "decoupled"
  order          = [dp.input_admission, dp.snapshot_selector, dp.core_assessment_engine, dp.local_owner_registry, dp.validation_presenter]
  basis          = "source"
  under          = workload.semantic_changes
  cites          = source.axiomatic_design_doc
}

# ---------------------------------------------------------------------------
# Level 3A: Children of DP2.1 (input_admission)
# ---------------------------------------------------------------------------

fr "select_and_parse_source" {
  alias      = "FR2.1.1"
  parent     = dp.input_admission
  need       = [need.detect_invalid_facts]
  statement  = "Select exact core files, immediate directory members, or manifest-listed files (enforcing symlink containment) and parse restricted native HCL syntax with exact source ranges."
  bounded_by = [constraint.go_native_hcl, constraint.offline_read_only]
  cites      = source.axiomatic_design_doc

  criterion "exact_input_and_syntax_admission" {
    statement      = "File selection rejects symlink escapes, absolute manifest paths, duplicate physical files, and wrong suffixes; syntax parsing accepts only literals and static traversals (plus unary minus on numeric literals) with exact file and byte/line ranges."
    metric         = "input selection enforces containment and uniqueness while syntax parsing rejects forbidden HCL expressions and retains exact source ranges"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.admit_and_resolve.criterion.lossless_checked_graph
    origin         = "proposed"
    cites          = source.axiomatic_design_doc
  }
}

fr "decode_and_resolve_graph" {
  alias      = "FR2.1.2"
  parent     = dp.input_admission
  need       = [need.detect_invalid_facts]
  statement  = "Decode admitted syntax trees into the pinned core, manifest, and attachment schemas and resolve typed references, namespaces, hierarchy acyclicity, and ownership rules without silent fallback."
  bounded_by = [constraint.pinned_core_v1]
  cites      = source.axiomatic_design_doc

  criterion "typed_graph_resolution" {
    statement      = "Schema decoding rejects unknown fields, nulls, bad enums, and duplicate labels; graph resolution validates all typed traversals, single design root, acyclic FR-DP hierarchy, sibling-set bounds, and unique state/module realization ownership."
    metric         = "admitted syntax decodes strictly to core/1 schema and resolves into a validated acyclic typed graph or reports exact structural/reference errors"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.admit_and_resolve.criterion.lossless_checked_graph
    origin         = "proposed"
    cites          = source.axiomatic_design_doc
  }
}

dp "file_and_syntax_admission" {
  alias          = "DP2.1.1"
  controls       = [fr.select_and_parse_source]
  responsibility = "Resolve symlinks and enforce path containment for file, directory, and manifest inputs, then parse each source with hashicorp/hcl/v2/hclsyntax under the restricted expression profile."
  decision       = "selected"
  owns_state     = [state.parsed_sources]
  bounded_by     = [constraint.go_native_hcl, constraint.offline_read_only]
  holds_if       = [assumption.fixed_expression_profile]
  cites          = source.axiomatic_design_doc
}

dp "alt_handwritten_subset_parser" {
  alias          = "DP2.1.1_ALT"
  controls       = [fr.select_and_parse_source]
  responsibility = "Implement a custom handwritten HCL subset lexer and parser instead of using hashicorp/hcl/v2."
  decision       = "rejected"
  why            = "Rejected because a custom subset parser risks diverging on native HCL numeric forms, heredocs, and source ranges."
  cites          = source.axiomatic_design_doc
}

dp "schema_and_graph_resolver" {
  alias          = "DP2.1.2"
  controls       = [fr.decode_and_resolve_graph]
  responsibility = "Decode restricted syntax trees into model.Core, model.Manifest, and model.Attachment structs and resolve namespaces, references, hierarchy, flows, and module containment into an immutable model.Graph."
  decision       = "selected"
  owns_state     = [state.resolved_graph]
  reads_state    = [state.parsed_sources]
  bounded_by     = [constraint.pinned_core_v1]
  holds_if       = [assumption.fixed_stage_contracts]
  cites          = source.axiomatic_design_doc
}

pv "pv_file_and_syntax_admission" {
  alias    = "PV2.1.1"
  realizes = [dp.file_and_syntax_admission]
  kind     = "go_packages"
  address  = "internal/input (input.go, manifest.go); internal/syntax (syntax.go)"
  cites    = source.axiomatic_design_doc
}

pv "pv_schema_and_graph_resolver" {
  alias    = "PV2.1.2"
  realizes = [dp.schema_and_graph_resolver]
  kind     = "go_packages"
  address  = "internal/schema (decode*.go, resolve*.go, fields.go); internal/model"
  cites    = source.axiomatic_design_doc
}

decision "syntax_parser" {
  addresses   = [fr.select_and_parse_source]
  context     = context.semantic_changes
  workload    = workload.semantic_changes
  horizon     = "v0.2.x offline CLI releases"
  selected    = "native_hcl_v2"
  provisional = true
  why         = "Using native hashicorp/hcl/v2 avoids custom parser drift on HCL literals, numbers, and heredocs while enforcing the restricted expression profile on the AST."
  cites       = source.axiomatic_design_doc

  candidate "native_hcl_v2" {
    dps = [dp.file_and_syntax_admission]
    information {
      basis = "unknown"
    }
  }

  candidate "handwritten_subset" {
    dps = [dp.alt_handwritten_subset_parser]
    information {
      basis = "unknown"
    }
  }
}

# Level 3A coupling matrix (FR2.1.1, FR2.1.2 x DP2.1.1, DP2.1.2) -> decoupled: DP2.1.1, DP2.1.2

influence {
  from             = [dp.file_and_syntax_admission]
  to               = fr.select_and_parse_source
  effect           = "material"
  mechanism        = "Input path selection and restricted HCL syntax admission directly control which files and expressions are accepted."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.axiomatic_design_doc
}

influence {
  from             = [dp.schema_and_graph_resolver]
  to               = fr.decode_and_resolve_graph
  effect           = "material"
  mechanism        = "Schema decoding and reference/hierarchy resolution govern typed entity admission and graph validity."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.axiomatic_design_doc
}

influence {
  from             = [dp.file_and_syntax_admission]
  to               = fr.decode_and_resolve_graph
  effect           = "material"
  mechanism        = "Selected file membership and admitted syntax trees directly supply the units decoded into the typed graph."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.axiomatic_design_doc
}

influence {
  from     = [dp.schema_and_graph_resolver]
  to       = fr.select_and_parse_source
  effect   = "none"
  because  = "Schema decoding and graph resolution run only on already parsed syntax units and do not alter file discovery or the restricted HCL expression profile."
  under    = workload.semantic_changes
  holds_if = [assumption.fixed_expression_profile, assumption.read_only_downstream]
  cites    = source.axiomatic_design_doc
}

expect "level3a_admission_decoupled" {
  scope          = dp.input_admission
  classification = "decoupled"
  order          = [dp.file_and_syntax_admission, dp.schema_and_graph_resolver]
  basis          = "source"
  under          = workload.semantic_changes
  cites          = source.axiomatic_design_doc
}
