# Diagram branch decomposition (Level 2B: FR3.1-FR3.5 / DP3.1-DP3.5; Level 3B:
# FR3.3.1-FR3.3.4 / DP3.3.1-DP3.3.4 under the payload builder; Level 3C:
# FR3.4.1-FR3.4.6 / DP3.4.1-DP3.4.6 under the workbench renderer), sibling
# influence matrices, rejected alternatives, decisions, states, and process
# variables. The Systems Engineering subsystem (DP3.4.4) lives in systems.ad.hcl.
#
# Architecture: Go derives every design fact into one embedded JSON payload;
# an embedded generic client script renders the workbench views from it.

# ---------------------------------------------------------------------------
# States owned by diagram leaf DPs (outer stages, payload builders, workbench)
# ---------------------------------------------------------------------------

state "diagram_request" {
  description = "Parsed diagram CLI request holding input path, profile, candidate, requested context, tool version, and optional output file path."
  cites       = source.diagram_plan
}

state "bridged_result" {
  description = "Completed validate.Result with non-nil Snapshot for each operating context (unconditional plus each declared context), or the blocked diagnostics of the requested context routed to stderr."
  cites       = [source.diagram_plan, source.workbench_plan]
}

state "model_records_payload" {
  description = "Plain JSON-tagged records projected from the resolved model (files, design, sources, workloads, assumptions, contexts, stakeholders, needs, constraints, FRs, DPs, decisions, couplings, states, process variables, modules, flows, scenarios, influences, default cells, expectations) with the language contract, hierarchy numbers, the inherited needs of each FR, the assessed feasibility of each candidate, and active and leaf ID sets."
  cites       = [source.workbench_plan]
}

state "context_snapshots" {
  description = "One Go-derived assessment snapshot for the unconditional context and one for each declared operating context, holding matrices, classifications, cycles, junction kinds, design orders, cell counts, build stages, one-influence trials, impacts, verified criteria, findings, and finding counts."
  cites       = [source.workbench_plan, source.reader_sections]
}

state "navigation_presets" {
  description = "Payload navigation data: page title, one entry per operating context with its availability, one focus preset per top-level FR branch, the default single FR and default scope, guide text for finding codes, junctions, and classifications, default context, tool version, profile, and candidate."
  cites       = [source.workbench_plan]
}

state "source_texts_payload" {
  description = "The text of every selected core file, keyed by the same input-relative file name that the payload records carry, in file-name order, with one fingerprint of all texts."
  cites       = [source.workbench_source_and_theme, source.reader_sections]
}

state "embedded_payload_document" {
  description = "The single HTML document skeleton holding the generator meta tag, the noscript notice, the inline stylesheet, the escaped JSON payload element, and the inline app script."
  cites       = source.workbench_plan
}

state "workbench_shell_state" {
  description = "Client-side workbench state: active reader section and tab, active operating context, selected record or matrix pair, browser history, search query, guide dialog, the branch filter that the tables share, and the URL hash route."
  cites       = source.workbench_plan
}

state "workbench_view_state" {
  description = "Client-side per-view selections: stakeholder filter, the opened levels of the design matrix, the influence under trial, the start of a what-if, and the finding tier and code filters."
  cites       = source.workbench_plan
}

state "source_panel_state" {
  description = "Client-side source panel state: open or closed, the shown file, and the highlighted start and end lines of the selected record."
  cites       = source.workbench_source_and_theme
}

state "color_theme_state" {
  description = "Client-side color theme state: the active theme (light or dark) on the document root, the reader's saved choice in browser storage, and the token values that SVG drawings resolve from the active theme."
  cites       = source.workbench_source_and_theme
}

state "rendered_html_bytes" {
  description = "Buffered, deterministic, self-contained HTML byte slice holding the workbench page with its embedded payload, inline CSS, and inline app script."
  cites       = [source.diagram_plan, source.workbench_plan]
}

state "delivered_diagram_output" {
  description = "Delivered HTML page on stdout or atomically replaced output file with preserved file permissions."
  cites       = source.diagram_plan
}

# ---------------------------------------------------------------------------
# Level 2B: Children of DP3 (diagram_pipeline)
# ---------------------------------------------------------------------------

fr "parse_diagram_request" {
  alias      = "FR3.1"
  parent     = dp.diagram_pipeline
  need       = [need.visual_design_diagram]
  statement  = "Accept one valid diagram command line (including -o/--output, validation flags, and --) or return a usage error with exit code 2 without accessing files."
  bounded_by = [constraint.pinned_core_v1]
  cites      = source.diagram_plan

  criterion "valid_diagram_request_or_exit2" {
    statement      = "Valid diagram invocations parse into one cli.Request (supporting -o FILE, --output FILE, --output=FILE, --profile, --candidate, --context, and --); invalid forms, repeated flags, or validate -o exit 2 without reading files."
    metric         = "diagram argument parsing produces one exact Request for valid invocations and exit code 2 without I/O for invalid invocations"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.generate_diagram.criterion.faithful_html_diagram
    origin         = "proposed"
    cites          = source.diagram_plan
  }
}

fr "bridge_validated_snapshot" {
  alias      = "FR3.2"
  parent     = dp.diagram_pipeline
  need       = [need.visual_design_diagram]
  statement  = "Run validate.Run once per operating context (the unconditional context plus each declared context) with the same profile and candidate and keep each exposed Snapshot; the requested context gates exit status and stderr by writing its blocked diagnostics to stderr and exiting 1 without creating or altering the output file."
  bounded_by = [constraint.offline_read_only, constraint.no_derived_logic_in_presentation]
  cites      = [source.diagram_plan, source.workbench_plan]

  criterion "shared_validation_assessment" {
    statement      = "For every operating context, the findings, scopes, and candidates fed to diagram.Build equal validate.Run for the same request with that context; when the requested context's Snapshot is nil, text diagnostics go to stderr, exit code is 1, and no output file is touched; a blocked non-requested context is recorded as unavailable in the payload and is not an error."
    metric         = "diagram runs validate.Run once per operating context with identical profile and candidate and gates blocked requested-context assessments to stderr with exit code 1"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.generate_diagram.criterion.faithful_html_diagram
    origin         = "proposed"
    cites          = [source.diagram_plan, source.workbench_plan]
  }
}

fr "build_workbench_payload" {
  alias      = "FR3.3"
  parent     = dp.diagram_pipeline
  need       = [need.visual_design_diagram, need.systems_engineering_views]
  statement  = "Build the deterministic workbench payload: the declared records, one Go-derived assessment snapshot per operating context, navigation presets with guide text, and the text of each selected core file, containing every design fact the client needs."
  bounded_by = [constraint.no_derived_logic_in_presentation, constraint.not_sysml]
  cites      = [source.diagram_plan, source.systems_plan, source.workbench_plan, source.workbench_source_and_theme]

  criterion "complete_deterministic_payload" {
    statement      = "diagram.Build performs no I/O, emits identical payload values for identical inputs, delivers every declared record, the text of every selected core file, the inherited needs and hierarchy numbers of the records, and every derived fact (matrices, classifications, cycles, junction kinds, design orders, cell counts, build stages, one-influence trials, impacts, verified criteria, findings and counts) for each operating context, preserves ? unknowns, and requires no derivation in the client."
    metric         = "pure diagram.Build derives a deterministic complete payload covering records, per-context snapshots, and navigation presets with zero undeclared links"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.generate_diagram.criterion.faithful_html_diagram
    origin         = "proposed"
    cites          = [source.diagram_plan, source.systems_plan, source.workbench_plan]
  }
}

fr "render_diagram_html" {
  alias      = "FR3.4"
  parent     = dp.diagram_pipeline
  need       = [need.visual_design_diagram, need.systems_engineering_views]
  statement  = "Render the payload into one deterministic, self-contained, context-escaped, WCAG 2.2 AA accessible interactive workbench page with inline CSS and an inline generic app script, including a panel that shows the source of a record and a light and a dark color theme."
  bounded_by = [constraint.go_native_hcl, constraint.self_contained_accessible_html, constraint.no_derived_logic_in_presentation]
  cites      = [source.diagram_plan, source.systems_plan, source.workbench_plan]

  criterion "self_contained_escaped_accessible_page" {
    statement      = "diagram.Render emits identical bytes for identical payload inputs with zero external network assets, context-escaped model text including JSON-in-script escaping, a noscript notice, keyboard-operable navigation, WCAG 2.2 AA reflow at 390 px and 1280 px, and >= 4.5:1 contrast in both color themes."
    metric         = "rendered workbench is byte-deterministic, self-contained, injection-escaped, keyboard operable, and passes 390 px / 1280 px reflow and contrast checks"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.generate_diagram.criterion.faithful_html_diagram
    origin         = "proposed"
    cites          = [source.diagram_plan, source.systems_plan, source.workbench_plan]
  }
}

fr "deliver_diagram_bytes" {
  alias      = "FR3.5"
  parent     = dp.diagram_pipeline
  need       = [need.visual_design_diagram]
  statement  = "Deliver the complete rendered HTML bytes to stdout or atomically replace an existing output file while preserving file permissions and leaving existing files intact on error."
  bounded_by = [constraint.pinned_core_v1]
  cites      = source.diagram_plan

  criterion "atomic_buffered_delivery" {
    statement      = "Rendered HTML buffers completely before writing to stdout or a same-directory temp file renamed over FILE (preserving existing mode or using 0644); missing parent directories or write errors exit 1 and leave FILE unchanged."
    metric         = "buffered diagram sink delivers full bytes to stdout or atomically replaces FILE while preserving permissions and cleaning up on error"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.generate_diagram.criterion.faithful_html_diagram
    origin         = "proposed"
    cites          = source.diagram_plan
  }
}

dp "diagram_arg_parser" {
  alias          = "DP3.1"
  controls       = [fr.parse_diagram_request]
  responsibility = "Extend the standard-Go CLI argument grammar with a dedicated diagram flag table (-o/--output plus validation flags) and dispatch to runDiagram."
  decision       = "selected"
  owns_state     = [state.diagram_request]
  cites          = source.diagram_plan
}

dp "diagram_assessment_bridge" {
  alias          = "DP3.2"
  controls       = [fr.bridge_validated_snapshot]
  responsibility = "Invoke validate.Run from cmd/adhcl/diagram.go once per operating context with the same profile and candidate, gate exit status on the requested context's non-nil Snapshot, and route its blocked result through report.Render to stderr."
  decision       = "selected"
  owns_state     = [state.bridged_result]
  reads_state    = [state.diagram_request, state.core_assessment, state.owner_assessments, state.composed_validation_result]
  holds_if       = [assumption.read_only_downstream]
  cites          = [source.diagram_plan, source.workbench_plan]
}

dp "diagram_view_builder" {
  alias          = "DP3.3"
  controls       = [fr.build_workbench_payload]
  responsibility = "Compose pure payload construction across the model records projection, the per-context assessment snapshots, the navigation presets with guide text, and the source texts of the selected core files."
  decision       = "selected"
  bounded_by     = [constraint.no_derived_logic_in_presentation, constraint.not_sysml]
  holds_if       = [assumption.read_only_downstream]
  cites          = [source.diagram_plan, source.systems_plan, source.workbench_plan]
}

dp "embedded_html_renderer" {
  alias          = "DP3.4"
  controls       = [fr.render_diagram_html]
  responsibility = "Render the payload as one self-contained page: embed the JSON and inline CSS and app script through render.go, and compose the workbench shell, the twelve workbench views, the Systems Engineering diagram subsystem, the source panel, and the color theme switch in the client script."
  decision       = "selected"
  reads_state    = [state.model_records_payload, state.context_snapshots, state.navigation_presets, state.source_texts_payload]
  bounded_by     = [constraint.go_native_hcl, constraint.self_contained_accessible_html, constraint.no_derived_logic_in_presentation]
  holds_if       = [assumption.read_only_downstream]
  cites          = [source.diagram_plan, source.systems_plan, source.workbench_plan]
}

dp "alt_server_rendered_templates" {
  alias          = "DP3.4_ALT_TMPL"
  controls       = [fr.render_diagram_html]
  responsibility = "Render every view as static server-side HTML and SVG through Go html/template, with the page readable and navigable by anchors without JavaScript."
  decision       = "rejected"
  why            = "Rejected for the workbench because the reference interactions (matrix mode, scope, depth, and row filters, impact selection, palette search over the whole model, pan and zoom, and per-context switching) would need every combination of view state pre-rendered into markup for every context, which inflates the page and still cannot respond to input. It does keep no-JS readability, which the workbench gives up on purpose and replaces with a noscript notice and a print stylesheet."
  cites          = [source.diagram_plan, source.workbench_plan]
}

dp "alt_external_js_renderer" {
  alias          = "DP3.4_ALT"
  controls       = [fr.render_diagram_html]
  responsibility = "Render diagrams client-side in the browser using an external JavaScript graph library such as Mermaid or Graphviz."
  decision       = "rejected"
  why            = "Rejected because client-side libraries add external dependencies or network loads, cannot guarantee byte-deterministic output, and cannot provide the custom impact highlighting and generalized filters the workbench needs."
  cites          = [source.diagram_plan, source.systems_plan, source.workbench_plan]
}

dp "buffered_diagram_sink" {
  alias          = "DP3.5"
  controls       = [fr.deliver_diagram_bytes]
  responsibility = "Write buffered HTML bytes to stdout or a same-directory temporary file with preserved mode followed by atomic os.Rename."
  decision       = "selected"
  owns_state     = [state.delivered_diagram_output]
  reads_state    = [state.diagram_request]
  cites          = source.diagram_plan
}

dp "alt_streaming_diagram_sink" {
  alias          = "DP3.5_ALT"
  controls       = [fr.deliver_diagram_bytes]
  responsibility = "Stream rendered output directly into the destination file handle without buffering."
  decision       = "rejected"
  why            = "Rejected because a render error midway through streaming corrupts or truncates an existing output file."
  cites          = source.diagram_plan
}

pv "pv_diagram_arg_parser" {
  alias    = "PV3.1"
  realizes = [dp.diagram_arg_parser]
  kind     = "go_package"
  address  = "internal/cli (arguments.go, cli.go)"
  cites    = source.diagram_plan
}

pv "pv_diagram_assessment_bridge" {
  alias    = "PV3.2"
  realizes = [dp.diagram_assessment_bridge]
  kind     = "go_file"
  address  = "cmd/adhcl/diagram.go:runDiagram; internal/validate/result.go:Result.Snapshot"
  cites    = [source.diagram_plan, source.workbench_plan]
}

pv "pv_buffered_diagram_sink" {
  alias    = "PV3.5"
  realizes = [dp.buffered_diagram_sink]
  kind     = "go_file"
  address  = "cmd/adhcl/diagram_output.go:deliverDiagram"
  cites    = source.diagram_plan
}

decision "diagram_rendering_strategy" {
  addresses   = [fr.render_diagram_html]
  context     = context.semantic_changes
  workload    = workload.semantic_changes
  horizon     = "v0.3.x offline CLI releases"
  selected    = "embedded_json_workbench"
  provisional = true
  why         = "Go computes every design fact into one embedded JSON payload and a generic inline script renders the interactive views, which keeps zero-network self-containment, byte determinism, and context escaping while allowing the reference interactions. It makes JavaScript a requirement for the page."
  cites       = [source.diagram_plan, source.systems_plan, source.workbench_plan]

  candidate "embedded_json_workbench" {
    dps = [dp.embedded_html_renderer]
    information {
      basis = "unknown"
    }
  }

  candidate "server_rendered_go_templates" {
    dps = [dp.alt_server_rendered_templates]
    information {
      basis = "unknown"
    }
  }

  candidate "external_js_diagram_lib" {
    dps = [dp.alt_external_js_renderer]
    information {
      basis = "unknown"
    }
  }
}

decision "diagram_output_delivery" {
  addresses   = [fr.deliver_diagram_bytes]
  context     = context.semantic_changes
  workload    = workload.semantic_changes
  horizon     = "v0.3.x offline CLI releases"
  selected    = "buffered_atomic_replace"
  provisional = true
  why         = "Buffering complete HTML bytes and renaming a same-directory temp file prevents partial writes from corrupting an existing output file."
  cites       = source.diagram_plan

  candidate "buffered_atomic_replace" {
    dps = [dp.buffered_diagram_sink]
    information {
      basis = "unknown"
    }
  }

  candidate "direct_template_stream" {
    dps = [dp.alt_streaming_diagram_sink]
    information {
      basis = "unknown"
    }
  }
}

# Level 2B coupling matrix (FR3.1-FR3.5 x DP3.1-DP3.5) -> decoupled: DP3.1, DP3.2, DP3.3, DP3.4, DP3.5

influence {
  from             = [dp.diagram_arg_parser]
  to               = fr.parse_diagram_request
  effect           = "material"
  mechanism        = "The diagram flag grammar directly governs valid request construction and usage error rejection."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.diagram_plan
}

influence {
  from             = [dp.diagram_assessment_bridge]
  to               = fr.bridge_validated_snapshot
  effect           = "material"
  mechanism        = "The diagram bridge invokes validate.Run once per operating context, gates on the requested context's non-nil Snapshot, and routes blocked diagnostics to stderr."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = [source.diagram_plan, source.workbench_plan]
}

influence {
  from             = [dp.diagram_view_builder]
  to               = fr.build_workbench_payload
  effect           = "material"
  mechanism        = "Pure payload builders directly determine the records, per-context snapshots, matrices, impacts, junction kinds, gaps, and navigation presets in the payload."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = [source.diagram_plan, source.systems_plan, source.workbench_plan]
}

influence {
  from             = [dp.embedded_html_renderer]
  to               = fr.render_diagram_html
  effect           = "material"
  mechanism        = "The payload embedding, inline stylesheet, and inline app script control markup structure, escaping, accessibility, keyboard operation, and determinism."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = [source.diagram_plan, source.workbench_plan]
}

influence {
  from             = [dp.buffered_diagram_sink]
  to               = fr.deliver_diagram_bytes
  effect           = "material"
  mechanism        = "The buffered sink controls stdout writes, temp-file creation, mode preservation, and atomic rename."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.diagram_plan
}

# Off-diagonal material effects in Level 2B
influence {
  from             = [dp.diagram_arg_parser]
  to               = fr.bridge_validated_snapshot
  effect           = "material"
  mechanism        = "Parsed diagram arguments select the input path, profile, candidate, and requested context passed into validate.Run."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.diagram_plan
}

influence {
  from             = [dp.diagram_arg_parser]
  to               = fr.build_workbench_payload
  effect           = "material"
  mechanism        = "The parsed --context value selects the default (initially active) context recorded in the payload navigation data, and the parsed profile and candidate are echoed there."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.workbench_plan
}

influence {
  from             = [dp.diagram_assessment_bridge]
  to               = fr.build_workbench_payload
  effect           = "material"
  mechanism        = "The per-context validate.Result values and Snapshots supply all assessed data and graph records read by diagram.Build."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = [source.diagram_plan, source.workbench_plan]
}

influence {
  from             = [dp.diagram_view_builder]
  to               = fr.render_diagram_html
  effect           = "material"
  mechanism        = "The client script reads the record fields, snapshot keys, and navigation presets of the payload; changing the payload shape requires matching client code."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = [source.diagram_plan, source.workbench_plan]
}

influence {
  from             = [dp.diagram_arg_parser]
  to               = fr.deliver_diagram_bytes
  effect           = "material"
  mechanism        = "Parsed -o/--output arguments select whether bytes are written to stdout or atomically replaced at a file path."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.diagram_plan
}

# Off-diagonal justified zeros in Level 2B
influence {
  from     = [dp.diagram_assessment_bridge, dp.diagram_view_builder, dp.embedded_html_renderer, dp.buffered_diagram_sink]
  to       = fr.parse_diagram_request
  effect   = "none"
  because  = "Argument parsing runs before validation, payload building, rendering, or delivery and does not depend on downstream diagram packages."
  under    = workload.semantic_changes
  holds_if = [assumption.fixed_stage_contracts]
  cites    = source.diagram_plan
}

influence {
  from     = [dp.diagram_view_builder, dp.embedded_html_renderer, dp.buffered_diagram_sink]
  to       = fr.bridge_validated_snapshot
  effect   = "none"
  because  = "Payload construction, HTML rendering, and byte delivery receive read-only validate.Result values and cannot alter validation assessment or blocked-snapshot gating."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.diagram_plan
}

influence {
  from     = [dp.embedded_html_renderer, dp.buffered_diagram_sink]
  to       = fr.build_workbench_payload
  effect   = "none"
  because  = "diagram.Build accepts only the per-context validate.Result values and the request echo, and neither the embedded page nor the byte sink computes or mutates payload data."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.diagram_plan
}

influence {
  from     = [dp.diagram_arg_parser, dp.diagram_assessment_bridge, dp.buffered_diagram_sink]
  to       = fr.render_diagram_html
  effect   = "none"
  because  = "diagram.Render accepts only a finished payload value and io.Writer; CLI parsing, snapshot bridging, and output delivery do not change the embedding or client rules."
  under    = workload.semantic_changes
  holds_if = [assumption.fixed_stage_contracts]
  cites    = source.diagram_plan
}

influence {
  from     = [dp.diagram_assessment_bridge, dp.diagram_view_builder, dp.embedded_html_renderer]
  to       = fr.deliver_diagram_bytes
  effect   = "none"
  because  = "The buffered sink treats the rendered HTML as opaque bytes and does not inspect validation results, payload values, or page structure."
  under    = workload.semantic_changes
  holds_if = [assumption.fixed_stage_contracts]
  cites    = source.diagram_plan
}

expect "level2b_diagram_decoupled" {
  scope          = dp.diagram_pipeline
  classification = "decoupled"
  order          = [dp.diagram_arg_parser, dp.diagram_assessment_bridge, dp.diagram_view_builder, dp.embedded_html_renderer, dp.buffered_diagram_sink]
  basis          = "source"
  under          = workload.semantic_changes
  cites          = [source.diagram_plan, source.workbench_plan]
}

# ---------------------------------------------------------------------------
# Level 3B: Children of DP3.3 (diagram_view_builder)
# ---------------------------------------------------------------------------

fr "project_model_records" {
  alias      = "FR3.3.1"
  parent     = dp.diagram_view_builder
  need       = [need.visual_design_diagram]
  statement  = "Project every declared model record with its source file and its start and end lines, every hierarchy number, the active and leaf ID sets, the inherited needs of each FR, the assessed feasibility of each decision candidate, and the language contract into plain JSON-tagged records without adding an assessment of its own."
  bounded_by = [constraint.no_derived_logic_in_presentation]
  cites      = [source.diagram_plan, source.workbench_plan]

  criterion "faithful_record_projection" {
    statement      = "Every declared record kind of the model, including default cells and expectations, appears in the payload with its source file and the start and end lines of its block, references kept as IDs, hierarchy numbers following sibling-set order, and the active and leaf FR and DP ID sets; an FR without a need of its own carries the needs that the schema's inheritance rule gives it and the FRs they come from; each candidate carries the feasibility that the active run assessed; no other link or field is added."
    metric         = "the payload record sets equal the resolved model records for every declared kind with hierarchy numbers and ID sets in sibling-set order"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.build_workbench_payload.criterion.complete_deterministic_payload
    origin         = "proposed"
    cites          = [source.diagram_plan, source.workbench_plan]
  }
}

fr "build_context_snapshots" {
  alias      = "FR3.3.2"
  parent     = dp.diagram_view_builder
  need       = [need.visual_design_diagram, need.systems_engineering_views]
  statement  = "Build one assessment snapshot for the unconditional context and one for each declared operating context, deriving every design fact in Go from that context's validate.Result, including the build stages of each scope and the classification that a scope would have without one of its cross influences."
  bounded_by = [constraint.no_derived_logic_in_presentation, constraint.not_sysml]
  cites      = [source.diagram_plan, source.systems_plan, source.workbench_plan]

  criterion "one_derived_snapshot_per_context" {
    statement      = "The payload holds exactly one snapshot for the unconditional context plus one per declared context, each carrying the matrices, classifications, cycles, junction kinds (uncoupled S, decoupled C, coupled F, unresolved ?), design orders, cell counts, impacts, verified criteria, and findings with counts of that context's assessment, with ? never recorded as 0; every scope with a design pairing lists stages in which no DP affects the FR of another DP of the same stage unless both are in one cycle, and every such sibling scope lists one trial for each known cross influence, which equals the assessment of the scope with that one effect set to none."
    metric         = "snapshot count equals the number of declared contexts plus one and each snapshot equals the assessment of its context"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.build_workbench_payload.criterion.complete_deterministic_payload
    origin         = "proposed"
    cites          = [source.diagram_plan, source.systems_plan, source.workbench_plan]
  }
}

fr "build_navigation_presets" {
  alias      = "FR3.3.3"
  parent     = dp.diagram_view_builder
  need       = [need.visual_design_diagram]
  statement  = "Generate the navigation presets and guide text from the model, the assessment, and the request: the operating contexts with their availability, the branch and single-FR focus presets of the requirement diagram, the default matrix scope, the meaning of each finding code, junction, and classification, the default context, tool version, profile, and candidate."
  bounded_by = [constraint.no_derived_logic_in_presentation]
  cites      = [source.workbench_plan]

  criterion "generalized_navigation_presets" {
    statement      = "The payload offers one focus preset per top-level FR branch, the first leaf FR as the single-FR focus, the first sibling scope with more than one FR as the default scope, one entry per assessed operating context that names the reason when it is blocked, a meaning and an action for every finding code, a meaning for every junction and classification, and no model-specific literal text."
    metric         = "navigation presets derive entirely from the declared model, the snapshots, and the request with no hard-coded model names"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.build_workbench_payload.criterion.complete_deterministic_payload
    origin         = "proposed"
    cites          = [source.workbench_plan]
  }
}

fr "project_source_texts" {
  alias      = "FR3.3.4"
  parent     = dp.diagram_view_builder
  need       = [need.visual_design_diagram]
  statement  = "Project the text of every selected core file into the payload, keyed by the file name that the payload records carry, exactly as validation read it, with one fingerprint of all texts."
  bounded_by = [constraint.offline_read_only, constraint.no_derived_logic_in_presentation]
  cites      = source.workbench_source_and_theme

  criterion "assessed_source_texts" {
    statement      = "The payload holds one source text per selected core file, in file-name order, equal byte for byte to the bytes that validation admitted, under the same input-relative name as the file field of the records it declares; the fingerprint depends on the names and texts alone and changes when any of them changes; diagram.Build reads no file."
    metric         = "every selected core file has exactly one payload source text equal to its admitted bytes under the records' file name"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.build_workbench_payload.criterion.complete_deterministic_payload
    origin         = "proposed"
    cites          = source.workbench_source_and_theme
  }
}

dp "model_records_projector" {
  alias          = "DP3.3.1"
  controls       = [fr.project_model_records]
  responsibility = "Project the resolved Graph and selection into plain JSON-tagged record structs, the language contract, hierarchy numbers, and active and leaf ID sets in records.go and build.go, with references kept as IDs and a stable order, taking inherited needs, leaf sets, and candidate feasibility from the assessment package."
  decision       = "selected"
  owns_state     = [state.model_records_payload]
  reads_state    = [state.bridged_result]
  holds_if       = [assumption.read_only_downstream]
  cites          = [source.diagram_plan, source.workbench_plan]
}

dp "context_snapshot_builder" {
  alias          = "DP3.3.2"
  controls       = [fr.build_context_snapshots]
  responsibility = "Map each operating context's validate.Result and Snapshot into one JSON-tagged snapshot in snapshots.go, reading matrix cells through the assessment accessor and deriving junction kinds, cell counts, finding tiers, and finding counts, taking design orders, impacts, verified criteria, build stages, and one-influence trials from the assessment package, and listing every context with its availability."
  decision       = "selected"
  owns_state     = [state.context_snapshots]
  reads_state    = [state.bridged_result, state.model_records_payload]
  holds_if       = [assumption.read_only_downstream]
  cites          = [source.diagram_plan, source.systems_plan, source.workbench_plan]
}

dp "navigation_guide_builder" {
  alias          = "DP3.3.3"
  controls       = [fr.build_navigation_presets]
  responsibility = "Derive navigation presets in navigation.go from the resolved graph, the active FR and DP sets, the projected leaf IDs, the snapshots, and the request echo, and hold the fixed guide text for finding codes, junctions, and classifications."
  decision       = "selected"
  owns_state     = [state.navigation_presets]
  reads_state    = [state.build_version, state.diagram_request, state.bridged_result, state.model_records_payload, state.context_snapshots]
  holds_if       = [assumption.read_only_downstream]
  cites          = [source.workbench_plan]
}

dp "source_text_projector" {
  alias          = "DP3.3.4"
  controls       = [fr.project_source_texts]
  responsibility = "Copy the admitted core sources that validate.Result exposes into JSON-tagged file and text records in sources.go, naming each file with the input-relative rule of the records projection, sorted by file name, and hash the names and texts into one short fingerprint."
  decision       = "selected"
  owns_state     = [state.source_texts_payload]
  reads_state    = [state.bridged_result]
  bounded_by     = [constraint.offline_read_only]
  holds_if       = [assumption.read_only_downstream]
  cites          = source.workbench_source_and_theme
}

pv "pv_model_records_projector" {
  alias    = "PV3.3.1"
  realizes = [dp.model_records_projector]
  kind     = "go_file"
  address  = "internal/diagram/records.go; internal/diagram/build.go"
  cites    = [source.diagram_plan, source.workbench_plan]
}

pv "pv_context_snapshot_builder" {
  alias    = "PV3.3.2"
  realizes = [dp.context_snapshot_builder]
  kind     = "go_file"
  address  = "internal/diagram/snapshots.go; internal/assessment/stages.go; internal/assessment/trial.go; internal/assessment/verified.go"
  cites    = [source.diagram_plan, source.workbench_plan]
}

pv "pv_navigation_guide_builder" {
  alias    = "PV3.3.3"
  realizes = [dp.navigation_guide_builder]
  kind     = "go_file"
  address  = "internal/diagram/navigation.go"
  cites    = source.workbench_plan
}

pv "pv_source_text_projector" {
  alias    = "PV3.3.4"
  realizes = [dp.source_text_projector]
  kind     = "go_file"
  address  = "internal/diagram/sources.go; internal/validate/result.go:Result.Sources"
  cites    = source.workbench_source_and_theme
}

# Level 3B coupling matrix (FR3.3.1-FR3.3.4 x DP3.3.1-DP3.3.4) -> decoupled: DP3.3.1, DP3.3.2, DP3.3.3, DP3.3.4

influence {
  from             = [dp.model_records_projector]
  to               = fr.project_model_records
  effect           = "material"
  mechanism        = "The records projector directly determines which records, hierarchy numbers, and ID sets enter the payload."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.workbench_plan
}

influence {
  from             = [dp.context_snapshot_builder]
  to               = fr.build_context_snapshots
  effect           = "material"
  mechanism        = "The snapshot builder directly derives the matrices, classifications, junction kinds, impacts, and findings of each operating context."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = [source.systems_plan, source.workbench_plan]
}

influence {
  from             = [dp.navigation_guide_builder]
  to               = fr.build_navigation_presets
  effect           = "material"
  mechanism        = "The navigation builder directly determines the filter and focus presets, guide text, and default context."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.workbench_plan
}

influence {
  from             = [dp.model_records_projector]
  to               = fr.build_context_snapshots
  effect           = "material"
  mechanism        = "Snapshots refer to matrices, impacts, and findings by the record IDs and hierarchy numbers that the records projector emits."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.workbench_plan
}

influence {
  from             = [dp.model_records_projector]
  to               = fr.build_navigation_presets
  effect           = "material"
  mechanism        = "The single-FR focus is the first projected leaf FR, and every preset names an FR by the ID that the projected records carry."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.workbench_plan
}

influence {
  from             = [dp.context_snapshot_builder]
  to               = fr.build_navigation_presets
  effect           = "material"
  mechanism        = "The snapshot builder lists the operating contexts with their availability, its matrix order gives the default scope, and its finding tiers enter the guide text of each finding code."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.workbench_plan
}

influence {
  from             = [dp.source_text_projector]
  to               = fr.project_source_texts
  effect           = "material"
  mechanism        = "The source text projector directly determines which file texts enter the payload, under which names, and in which order."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.workbench_source_and_theme
}

influence {
  from             = [dp.model_records_projector]
  to               = fr.project_source_texts
  effect           = "material"
  mechanism        = "A source text is found from a record by its file name, so the input-relative naming rule of the records projection fixes the names that the source texts must carry."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.workbench_source_and_theme
}

influence {
  from     = [dp.context_snapshot_builder, dp.navigation_guide_builder]
  to       = fr.project_source_texts
  effect   = "none"
  because  = "The source texts come from the admitted sources of the active run alone; snapshots and navigation presets neither read nor change them."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.workbench_source_and_theme
}

influence {
  from     = [dp.source_text_projector]
  to       = fr.build_navigation_presets
  effect   = "none"
  because  = "Navigation presets derive from the graph, the records, the snapshots, and the request echo; they never read the source texts."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.workbench_source_and_theme
}

influence {
  from     = [dp.context_snapshot_builder, dp.navigation_guide_builder, dp.source_text_projector]
  to       = fr.project_model_records
  effect   = "none"
  because  = "The records projector reads only the resolved Graph and selection and is built before snapshots, navigation presets, and source texts, which never alter projected records."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.workbench_plan
}

influence {
  from     = [dp.navigation_guide_builder, dp.source_text_projector]
  to       = fr.build_context_snapshots
  effect   = "none"
  because  = "Snapshots are derived from each context's assessment and the projected records alone; navigation presets and source texts are derived separately and never alter them."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.workbench_plan
}

expect "level3b_diagram_views_decoupled" {
  scope          = dp.diagram_view_builder
  classification = "decoupled"
  order          = [dp.model_records_projector, dp.context_snapshot_builder, dp.navigation_guide_builder, dp.source_text_projector]
  basis          = "source"
  under          = workload.semantic_changes
  cites          = [source.diagram_plan, source.workbench_plan]
}

# ---------------------------------------------------------------------------
# Level 3C: Children of DP3.4 (embedded_html_renderer)
# ---------------------------------------------------------------------------

fr "embed_workbench_payload" {
  alias      = "FR3.4.1"
  parent     = dp.embedded_html_renderer
  need       = [need.visual_design_diagram]
  statement  = "Embed the payload, the inline stylesheet, and the inline app script into one HTML document with a noscript notice and the generator tag, escaping model text so that no model string can end or open an element."
  bounded_by = [constraint.go_native_hcl, constraint.self_contained_accessible_html]
  cites      = [source.diagram_plan, source.workbench_plan]

  criterion "deterministic_escaped_payload_document" {
    statement      = "Identical payloads yield identical document bytes; the JSON element escapes <, >, &, U+2028, and U+2029 so a model string such as '</script>' cannot terminate it; the document loads nothing from outside itself, its only outside addresses are the fixed reading links of the guide, and it has no timestamps, a noscript notice, and the generator meta tag with the tool version."
    metric         = "embedded document is byte-deterministic, injection-safe in JSON-in-script position, and loads no outside resource"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.render_diagram_html.criterion.self_contained_escaped_accessible_page
    origin         = "proposed"
    cites          = [source.diagram_plan, source.workbench_plan]
  }
}

fr "render_workbench_shell" {
  alias      = "FR3.4.2"
  parent     = dp.embedded_html_renderer
  need       = [need.visual_design_diagram]
  statement  = "Provide the page frame: an overview and three reader sections (Product, Engineering, Axiomatic Design) whose tabs come from a view registry, URL hash routing with browser history, a search over payload records, a reading panel that explains the selected record or matrix pair, a guide to the method with an example from the design, an operating-context switcher, assessed-JSON export, print, and keyboard shortcuts."
  bounded_by = [constraint.self_contained_accessible_html, constraint.no_derived_logic_in_presentation]
  cites      = [source.workbench_plan, source.reader_sections]

  criterion "keyboard_navigable_shell" {
    statement      = "Every section, tab, search result, selection, the guide, and the context switcher are reachable by keyboard (keys 1-4, Cmd/Ctrl+K, /, ?, Esc); a tab whose record kinds are absent from the model is not offered; the hash route restores the tab, the selection, and the context, and Back restores the earlier one; switching context swaps to that context's payload snapshot without recomputation; export writes the assessed JSON from the payload; print uses the print stylesheet."
    metric         = "workbench shell operations are keyboard reachable and restore state from the URL hash while computing no design facts"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.render_diagram_html.criterion.self_contained_escaped_accessible_page
    origin         = "proposed"
    cites          = [source.workbench_plan]
  }
}

fr "render_workbench_views" {
  alias      = "FR3.4.3"
  parent     = dp.embedded_html_renderer
  need       = [need.visual_design_diagram]
  statement  = "Render the overview, the need map, what each need gets, decisions, build order, what-if, scenarios, findings, needs to FRs, FRs to DPs, DPs to PVs, and premises from the active snapshot, indexing, filtering, searching, and laying out only what the payload delivers."
  bounded_by = [constraint.self_contained_accessible_html, constraint.no_derived_logic_in_presentation]
  cites      = [source.workbench_plan, source.reader_sections]

  criterion "payload_faithful_views" {
    statement      = "Twelve views render only payload facts: every classification, order, cycle, build stage, trial, and verified criterion equals the payload value of the active context; a count of checks names each other context whose snapshot verifies more criteria; a cell with an unknown effect is marked unknown and a pair that the model does not write stays empty, and neither is ever shown as no effect; every filter option comes from the records; and no link is invented."
    metric         = "count of workbench views that render solely from payload facts with ? preserved"
    op             = "=="
    value          = 12
    unit           = "views"
    under          = workload.semantic_changes
    allocated_from = fr.render_diagram_html.criterion.self_contained_escaped_accessible_page
    origin         = "proposed"
    cites          = [source.workbench_plan]
  }
}

fr "build_systems_diagrams" {
  alias      = "FR3.4.4"
  parent     = dp.embedded_html_renderer
  need       = [need.systems_engineering_views]
  statement  = "Render the six systems engineering diagrams (requirement diagram, functional decomposition tree, requirements traceability matrix, module structure, measures tree, and module junction), and their plain-English explanations from the payload, each in the reader section where its reader looks, with a shared pan, zoom, and export canvas for the box-and-edge drawings."
  bounded_by = [constraint.no_derived_logic_in_presentation, constraint.not_sysml, constraint.self_contained_accessible_html]
  cites      = [source.systems_plan, source.workbench_plan]

  criterion "complete_systems_engineering_views" {
    statement      = "All six diagrams build purely from declared payload facts, include plain-English What/How/Who explanations, and appear as tabs of the Engineering and Axiomatic Design sections."
    metric         = "systems engineering subsystem renders all six explained, gap-aware views deterministically from the payload without undeclared links"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.render_diagram_html.criterion.self_contained_escaped_accessible_page
    origin         = "proposed"
    cites          = [source.systems_plan, source.workbench_plan]
  }
}

fr "show_record_source" {
  alias      = "FR3.4.5"
  parent     = dp.embedded_html_renderer
  need       = [need.visual_design_diagram]
  statement  = "Show the raw .ad.hcl source beside the view, in the place of the reading panel: the block of the selected record with its lines highlighted, or any selected core file, from the payload source texts, with names that lead to their records. While it is closed, quote the block of the selected record in the reading panel."
  bounded_by = [constraint.self_contained_accessible_html, constraint.no_derived_logic_in_presentation]
  cites      = [source.workbench_source_and_theme, source.reader_sections]

  criterion "record_source_panel" {
    statement      = "A top-bar switch and the source control of every record that has a source location open the panel on that record's file with exactly its start to end lines highlighted and scrolled into view; the panel follows the selection and offers every core file; the text equals the payload source text with line numbers; Escape closes the panel before it clears the selection; the panel makes no network request."
    metric         = "source panel shows the exact payload text of the chosen file, highlights exactly the record's start to end lines, and closes by keyboard"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.render_diagram_html.criterion.self_contained_escaped_accessible_page
    origin         = "proposed"
    cites          = source.workbench_source_and_theme
  }
}

fr "switch_color_theme" {
  alias      = "FR3.4.6"
  parent     = dp.embedded_html_renderer
  need       = [need.visual_design_diagram]
  statement  = "Offer a light and a dark color theme through a switch in the top bar, open in the reader's saved choice or else the system color scheme, keep the choice for later pages, and draw every color of the page, the panels, and the SVG diagrams from the active theme."
  bounded_by = [constraint.self_contained_accessible_html]
  cites      = source.workbench_source_and_theme

  criterion "two_readable_themes" {
    statement      = "Both themes define the same color tokens and every text and background token pair that the page uses meets >= 4.5:1 contrast in each theme; the switch changes the theme by pointer and by keyboard and states its state through aria-pressed; the page opens in the saved choice, else in prefers-color-scheme; the client script and stylesheet hold no color outside the two token sets; the PNG export uses the active theme; printing uses the light theme."
    metric         = "both themes pass the token contrast check, the switch toggles and persists the theme, and no color literal exists outside the token sets"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.render_diagram_html.criterion.self_contained_escaped_accessible_page
    origin         = "proposed"
    cites          = source.workbench_source_and_theme
  }
}

dp "payload_embedder" {
  alias          = "DP3.4.1"
  controls       = [fr.embed_workbench_payload]
  responsibility = "Assemble the HTML document from the embedded workbench.html.tmpl in render.go: generator meta tag with the tool version, noscript notice, inline workbench.css, the payload as one JSON element with HTML-significant characters escaped, and the inline client scripts of assets/js joined in one fixed order inside one function scope, with a stable key order."
  decision       = "selected"
  owns_state     = [state.embedded_payload_document, state.rendered_html_bytes]
  reads_state    = [state.build_version, state.model_records_payload, state.context_snapshots, state.navigation_presets, state.source_texts_payload]
  bounded_by     = [constraint.go_native_hcl, constraint.self_contained_accessible_html]
  holds_if       = [assumption.read_only_downstream]
  cites          = [source.diagram_plan, source.workbench_plan]
}

dp "workbench_shell" {
  alias          = "DP3.4.2"
  controls       = [fr.render_workbench_shell]
  responsibility = "Provide the generic app frame in data.js, parts.js, panel.js, guide.js, shell.js, and workbench.css: payload indexes and text parts, a view registry with optional hooks for selection, keys, and pointer notes, one fixed table of sections, tabs, and record homes by view ID that builds the section and tab bars and the number shortcuts, the branch filter that the tables share, hash routing over browser history, search, the reading panel, the guide dialog, the context switcher, the assessed-JSON export, and the print stylesheet."
  decision       = "selected"
  owns_state     = [state.workbench_shell_state]
  reads_state    = [state.embedded_payload_document, state.navigation_presets]
  bounded_by     = [constraint.self_contained_accessible_html, constraint.no_derived_logic_in_presentation]
  holds_if       = [assumption.read_only_downstream]
  cites          = [source.workbench_plan]
}

dp "workbench_views" {
  alias          = "DP3.4.3"
  controls       = [fr.render_workbench_views]
  responsibility = "Register the twelve view renderers of overview.js, product.js, engineering.js, and axiomatic.js, each reading the active snapshot and navigation presets and keeping its own selection state."
  decision       = "selected"
  owns_state     = [state.workbench_view_state]
  reads_state    = [state.embedded_payload_document, state.workbench_shell_state, state.navigation_presets]
  bounded_by     = [constraint.self_contained_accessible_html, constraint.no_derived_logic_in_presentation]
  holds_if       = [assumption.read_only_downstream]
  cites          = [source.workbench_plan, source.reader_sections]
}

dp "alt_seven_view_rail" {
  alias          = "DP3.4.3_ALT_RAIL"
  controls       = [fr.render_workbench_views]
  responsibility = "Register seven equal views in one rail (overview, domain board, requirements tree, design matrix, SE diagrams, decisions, and risks), each built on Axiomatic Design terms."
  decision       = "superseded"
  why            = "Superseded because every view expects a reader who knows the method: a product person finds no answer to what a need gets, an engineer finds no build order, and the reasons for a choice stay behind an inspector."
  cites          = [source.workbench_plan, source.reader_sections]
}

dp "systems_diagrams_subsystem" {
  alias          = "DP3.4.4"
  controls       = [fr.build_systems_diagrams]
  responsibility = "Compose the fixed plain-English diagram catalog, the tree and graph layout engines, the six independent SE diagram builders, and the shared pan/zoom/export canvas in the client scripts."
  decision       = "selected"
  reads_state    = [state.embedded_payload_document, state.workbench_shell_state]
  bounded_by     = [constraint.no_derived_logic_in_presentation, constraint.not_sysml, constraint.self_contained_accessible_html]
  holds_if       = [assumption.read_only_downstream]
  cites          = [source.systems_plan, source.workbench_plan]
}

dp "source_panel" {
  alias          = "DP3.4.5"
  controls       = [fr.show_record_source]
  responsibility = "Own the source panel in source.js and workbench.css: quote a record's block for the reading panel with the control that opens the full file, show the panel beside the view from that control or from the top-bar switch, render the payload text as numbered lines whose every character passes the one HTML escaping function, link the names that are records, highlight and scroll to the selected record's lines, offer a file picker, and close it on Escape before the selection."
  decision       = "selected"
  owns_state     = [state.source_panel_state]
  reads_state    = [state.embedded_payload_document]
  bounded_by     = [constraint.self_contained_accessible_html, constraint.no_derived_logic_in_presentation]
  holds_if       = [assumption.read_only_downstream]
  cites          = source.workbench_source_and_theme
}

dp "alt_source_view" {
  alias          = "DP3.4.5_ALT_VIEW"
  controls       = [fr.show_record_source]
  responsibility = "Register a Source tab that shows one core file at a time in the main content area."
  decision       = "rejected"
  why            = "Rejected because opening the source replaces the view that the reader is inspecting, so the record and its source cannot be read side by side."
  cites          = source.workbench_source_and_theme
}

dp "alt_file_links" {
  alias          = "DP3.4.5_ALT_LINK"
  controls       = [fr.show_record_source]
  responsibility = "Link each record location to its .ad.hcl file on disk and let the browser open that file."
  decision       = "rejected"
  why            = "Rejected because the page must stay self-contained and portable: a moved or shared page loses the files, a later edit makes the file differ from the assessed text, and a plain file view cannot highlight the record's lines."
  cites          = source.workbench_source_and_theme
}

dp "color_theme_switcher" {
  alias          = "DP3.4.6"
  controls       = [fr.switch_color_theme]
  responsibility = "Own the light and dark token sets in workbench.css (:root and, on screen only, :root[data-theme=dark]) and theme.js: at boot set data-theme on the root from the saved choice or matchMedia; toggle, save, and announce the theme from the top-bar switch; resolve SVG colors from the tokens through one tok() lookup; and redraw the active view after a switch."
  decision       = "selected"
  owns_state     = [state.color_theme_state]
  bounded_by     = [constraint.self_contained_accessible_html]
  holds_if       = [assumption.read_only_downstream]
  cites          = source.workbench_source_and_theme
}

dp "alt_invert_filter" {
  alias          = "DP3.4.6_ALT_INVERT"
  controls       = [fr.switch_color_theme]
  responsibility = "Darken the page by applying a CSS invert and hue-rotate filter to the whole document."
  decision       = "rejected"
  why            = "Rejected because the filter shifts the semantic hues of the matrix and junction colors, distorts exported PNG files, and gives no contrast guarantee for any text and background pair."
  cites          = source.workbench_source_and_theme
}

dp "alt_system_scheme_only" {
  alias          = "DP3.4.6_ALT_SYSTEM"
  controls       = [fr.switch_color_theme]
  responsibility = "Follow only the prefers-color-scheme media query and offer no switch."
  decision       = "rejected"
  why            = "Rejected because the reader cannot choose a theme that differs from the system setting, for example to print or to share a screenshot, and the request asks for a switch."
  cites          = source.workbench_source_and_theme
}

pv "pv_payload_embedder" {
  alias    = "PV3.4.1"
  realizes = [dp.payload_embedder]
  kind     = "go_templates_embed"
  address  = "internal/diagram/render.go; internal/diagram/assets/workbench.html.tmpl"
  cites    = [source.diagram_plan, source.workbench_plan]
}

pv "pv_workbench_shell" {
  alias    = "PV3.4.2"
  realizes = [dp.workbench_shell]
  kind     = "js_css_files"
  address  = "internal/diagram/assets/js/data.js; internal/diagram/assets/js/parts.js; internal/diagram/assets/js/panel.js; internal/diagram/assets/js/guide.js; internal/diagram/assets/js/shell.js; internal/diagram/assets/workbench.css"
  cites    = [source.workbench_plan]
}

pv "pv_workbench_views" {
  alias    = "PV3.4.3"
  realizes = [dp.workbench_views]
  kind     = "js_file"
  address  = "internal/diagram/assets/js/overview.js; internal/diagram/assets/js/product.js; internal/diagram/assets/js/engineering.js; internal/diagram/assets/js/axiomatic.js"
  cites    = [source.workbench_plan]
}

pv "pv_source_panel" {
  alias    = "PV3.4.5"
  realizes = [dp.source_panel]
  kind     = "js_css_files"
  address  = "internal/diagram/assets/js/source.js; internal/diagram/assets/workbench.css (.src)"
  cites    = source.workbench_source_and_theme
}

decision "source_display_strategy" {
  addresses   = [fr.show_record_source]
  context     = context.semantic_changes
  workload    = workload.semantic_changes
  horizon     = "v0.3.x offline CLI releases"
  selected    = "side_panel"
  provisional = true
  why         = "A panel beside the current view keeps the selected record and its source visible together, and it reads the embedded source texts, so the page stays self-contained and shows the text that was assessed."
  cites       = source.workbench_source_and_theme

  candidate "side_panel" {
    dps = [dp.source_panel]
    information {
      basis = "unknown"
    }
  }

  candidate "source_view" {
    dps = [dp.alt_source_view]
    information {
      basis = "unknown"
    }
  }

  candidate "file_links" {
    dps = [dp.alt_file_links]
    information {
      basis = "unknown"
    }
  }
}

decision "page_organization_strategy" {
  addresses   = [fr.render_workbench_views]
  context     = context.semantic_changes
  workload    = workload.semantic_changes
  horizon     = "v0.3.x offline CLI releases"
  selected    = "reader_sections"
  provisional = true
  why         = "Sections named after what a reader wants to know let product people and engineers start without the method, and the Axiomatic Design section keeps the zigzag and the matrices in the form that an expert expects."
  cites       = source.reader_sections

  candidate "reader_sections" {
    dps = [dp.workbench_views]
    information {
      basis = "unknown"
    }
  }

  candidate "seven_view_rail" {
    dps = [dp.alt_seven_view_rail]
    information {
      basis = "unknown"
    }
  }
}

pv "pv_color_theme_switcher" {
  alias    = "PV3.4.6"
  realizes = [dp.color_theme_switcher]
  kind     = "js_css_files"
  address  = "internal/diagram/assets/js/theme.js; internal/diagram/assets/workbench.css (:root tokens, :root[data-theme=dark]); internal/diagram/assets/workbench.html.tmpl (#theme-toggle)"
  cites    = source.workbench_source_and_theme
}

decision "color_theme_strategy" {
  addresses   = [fr.switch_color_theme]
  context     = context.semantic_changes
  workload    = workload.semantic_changes
  horizon     = "v0.3.x offline CLI releases"
  selected    = "token_sets_with_switch"
  provisional = true
  why         = "Two explicit token sets keep the semantic hues and let each text and background pair be checked for contrast, and a saved switch lets the reader override the system setting."
  cites       = source.workbench_source_and_theme

  candidate "token_sets_with_switch" {
    dps = [dp.color_theme_switcher]
    information {
      basis = "unknown"
    }
  }

  candidate "invert_filter" {
    dps = [dp.alt_invert_filter]
    information {
      basis = "unknown"
    }
  }

  candidate "system_scheme_only" {
    dps = [dp.alt_system_scheme_only]
    information {
      basis = "unknown"
    }
  }
}

# Level 3C coupling matrix (FR3.4.1-FR3.4.6 x DP3.4.1-DP3.4.6) -> decoupled: DP3.4.1, DP3.4.2, DP3.4.3, DP3.4.4, DP3.4.5, DP3.4.6

influence {
  from             = [dp.payload_embedder]
  to               = fr.embed_workbench_payload
  effect           = "material"
  mechanism        = "The embedder directly determines the document skeleton, JSON escaping, and byte stability."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.workbench_plan
}

influence {
  from             = [dp.workbench_shell]
  to               = fr.render_workbench_shell
  effect           = "material"
  mechanism        = "The shell directly governs sections, routing, search, the reading panel, the guide, context switching, export, print, and shortcuts."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.workbench_plan
}

influence {
  from             = [dp.workbench_views]
  to               = fr.render_workbench_views
  effect           = "material"
  mechanism        = "The view renderers directly determine what each of the twelve views shows and how it filters."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.workbench_plan
}

influence {
  from             = [dp.systems_diagrams_subsystem]
  to               = fr.build_systems_diagrams
  effect           = "material"
  mechanism        = "The systems engineering subsystem directly builds the six SE diagrams, their explanations, layouts, and the shared canvas."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = [source.systems_plan, source.workbench_plan]
}

influence {
  from             = [dp.payload_embedder]
  to               = fr.render_workbench_shell
  effect           = "material"
  mechanism        = "The shell reads the parsed payload (records for the search, the reading panel, and the guide, snapshots and context entries for the context switcher) that the embedder delivers."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.workbench_plan
}

influence {
  from             = [dp.payload_embedder]
  to               = fr.render_workbench_views
  effect           = "material"
  mechanism        = "Every view reads the parsed payload that the embedder delivers; a wrongly escaped or split payload leaves the views without data."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.workbench_plan
}

influence {
  from             = [dp.payload_embedder]
  to               = fr.build_systems_diagrams
  effect           = "material"
  mechanism        = "The SE diagram builders read the parsed payload that the embedder delivers."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.workbench_plan
}

influence {
  from             = [dp.workbench_shell]
  to               = fr.render_workbench_views
  effect           = "material"
  mechanism        = "The shell mounts each registered view, holds the active context and route that views read, supplies the payload indexes and text parts that views use, and holds the reading panel that view elements open."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.workbench_plan
}

influence {
  from             = [dp.workbench_shell]
  to               = fr.build_systems_diagrams
  effect           = "material"
  mechanism        = "The SE diagrams register as tabs, receive the active context, route, and selection, and open the reading panel through the shell."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.workbench_plan
}

influence {
  from             = [dp.source_panel]
  to               = fr.show_record_source
  effect           = "material"
  mechanism        = "The source panel directly determines which file and lines it shows, how it highlights and scrolls to them, and how it opens and closes."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.workbench_source_and_theme
}

influence {
  from             = [dp.payload_embedder]
  to               = fr.show_record_source
  effect           = "material"
  mechanism        = "The document template holds the panel element and its top-bar control, and the panel reads the source texts from the parsed payload that the embedder delivers."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.workbench_source_and_theme
}

influence {
  from             = [dp.workbench_shell]
  to               = fr.show_record_source
  effect           = "material"
  mechanism        = "The shell holds the selection that the panel follows, gives the panel the side area of the page while it is open, closes it on the first Escape, and places the quoted block with its source control in the reading panel."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.workbench_source_and_theme
}

influence {
  from     = [dp.workbench_views, dp.systems_diagrams_subsystem]
  to       = fr.show_record_source
  effect   = "none"
  because  = "The views and the SE diagrams only carry controls that name a file or a record; the panel alone decides which text and lines it shows for them, and it reads none of their output or filter state."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.workbench_source_and_theme
}

influence {
  from     = [dp.source_panel]
  to       = fr.render_workbench_shell
  effect   = "none"
  because  = "The shell decides when the side area holds the panel instead of the reading panel, and what the reading panel says about a record does not depend on how the panel lays out or highlights text; routing, search, the guide, and the context switcher work the same with or without it."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.workbench_source_and_theme
}

influence {
  from     = [dp.source_panel]
  to       = fr.render_workbench_views
  effect   = "none"
  because  = "The panel sits beside the view and never reads or changes the facts, filters, or links that the twelve views show."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.workbench_source_and_theme
}

influence {
  from     = [dp.source_panel]
  to       = fr.build_systems_diagrams
  effect   = "none"
  because  = "The SE diagram builders and canvas never read the panel, and the panel never changes their drawings."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.workbench_source_and_theme
}

influence {
  from     = [dp.workbench_shell, dp.workbench_views, dp.systems_diagrams_subsystem, dp.source_panel, dp.color_theme_switcher]
  to       = fr.embed_workbench_payload
  effect   = "none"
  because  = "The embedder serializes whatever payload it is given and inlines the script as opaque text, independent of what the client does with it."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.workbench_plan
}

influence {
  from     = [dp.workbench_views, dp.systems_diagrams_subsystem]
  to       = fr.render_workbench_shell
  effect   = "none"
  because  = "The shell reaches a view only through its registry entry (label, has, draw, mark, and the optional hooks) and never reads view internals, so changing what a registered view draws or keeps does not change routing, search, the reading panel, or the guide."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.workbench_plan
}

influence {
  from     = [dp.systems_diagrams_subsystem]
  to       = fr.render_workbench_views
  effect   = "none"
  because  = "The twelve workbench views and the SE diagrams are independent registered views that read the payload and shell state but not each other's output."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.workbench_plan
}

influence {
  from     = [dp.workbench_views]
  to       = fr.build_systems_diagrams
  effect   = "none"
  because  = "The SE diagram builders and canvas read the payload and shell services directly and do not read the output or filter state of the twelve workbench views."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.workbench_plan
}

influence {
  from             = [dp.color_theme_switcher]
  to               = fr.switch_color_theme
  effect           = "material"
  mechanism        = "The token sets fix every color and its contrast in each theme, and the switch logic decides which theme is active and whether the choice is kept."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.workbench_source_and_theme
}

influence {
  from             = [dp.payload_embedder]
  to               = fr.switch_color_theme
  effect           = "material"
  mechanism        = "The document template holds the theme switch in the top bar and the color-scheme declaration, and it inlines the stylesheet that holds the token sets."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.workbench_source_and_theme
}

influence {
  from             = [dp.workbench_shell, dp.workbench_views, dp.systems_diagrams_subsystem, dp.source_panel]
  to               = fr.switch_color_theme
  effect           = "material"
  mechanism        = "Each part chooses the token of every color it draws; one color written as a literal, or one text and background pair with too little contrast, breaks the dark or the light theme. The theme also redraws the active view through the shell's render."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.workbench_source_and_theme
}

influence {
  from     = [dp.color_theme_switcher]
  to       = fr.render_workbench_shell
  effect   = "none"
  because  = "A theme switch changes token values only; the sections, routes, search, reading panel, guide, context switcher, export, print, and keys work the same in both themes."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.workbench_source_and_theme
}

influence {
  from     = [dp.color_theme_switcher]
  to       = fr.render_workbench_views
  effect   = "none"
  because  = "Token values change only colors, never which facts, filters, counts, or ? cells a view shows."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.workbench_source_and_theme
}

influence {
  from     = [dp.color_theme_switcher]
  to       = fr.build_systems_diagrams
  effect   = "none"
  because  = "Token values change only colors, never which boxes, arrows, labels, tabs, or explanations a diagram shows, and the export matches the visible drawing in either theme."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.workbench_source_and_theme
}

influence {
  from     = [dp.color_theme_switcher]
  to       = fr.show_record_source
  effect   = "none"
  because  = "Token values change only colors, never which file, text, or lines the source panel shows or how it opens and closes."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.workbench_source_and_theme
}

expect "level3c_workbench_renderer_decoupled" {
  scope          = dp.embedded_html_renderer
  classification = "decoupled"
  order          = [dp.payload_embedder, dp.workbench_shell, dp.workbench_views, dp.systems_diagrams_subsystem, dp.source_panel, dp.color_theme_switcher]
  basis          = "source"
  under          = workload.semantic_changes
  cites          = [source.diagram_plan, source.workbench_plan]
}
