# Logical module structure (composite subsystem hierarchy and 28 leaf
# realization modules with full architecture-profile contracts) and runtime
# command flows.

# ---------------------------------------------------------------------------
# Composite subsystem modules (containment hierarchy for D9)
# ---------------------------------------------------------------------------

module "adhcl_cli" {
  alias    = "M0"
  contains = [module.version_cmd, module.validation_subsystem, module.diagram_subsystem]
  cites    = [source.axiomatic_design_doc, source.diagram_plan]
}

module "validation_subsystem" {
  alias    = "M2"
  within   = module.adhcl_cli
  contains = [module.admission_subsystem, module.snapshot_selector, module.core_assessment, module.local_owners, module.validation_delivery]
  cites    = source.axiomatic_design_doc
}

module "admission_subsystem" {
  alias    = "M2.1"
  within   = module.validation_subsystem
  contains = [module.source_admission, module.schema_resolution]
  cites    = source.axiomatic_design_doc
}

module "diagram_subsystem" {
  alias    = "M3"
  within   = module.adhcl_cli
  contains = [module.diagram_cli, module.diagram_bridge, module.diagram_view_subsystem, module.diagram_renderer, module.diagram_sink]
  cites    = [source.diagram_plan, source.workbench_plan]
}

module "diagram_view_subsystem" {
  alias    = "M3.3"
  within   = module.diagram_subsystem
  contains = [module.records_projection, module.context_snapshots, module.navigation_guide, module.source_texts]
  cites    = [source.diagram_plan, source.workbench_plan]
}

module "diagram_renderer" {
  alias    = "M3.4"
  within   = module.diagram_subsystem
  contains = [module.payload_embedding, module.workbench_shell, module.workbench_views, module.systems_subsystem, module.source_panel, module.color_theme]
  cites    = [source.diagram_plan, source.workbench_plan]
}

module "systems_subsystem" {
  alias    = "M3.4.4"
  within   = module.diagram_renderer
  contains = [module.se_text, module.se_layouts, module.se_builders_subsystem, module.se_canvas]
  cites    = [source.systems_plan, source.workbench_plan]
}

module "se_builders_subsystem" {
  alias  = "M3.4.4.3"
  within = module.systems_subsystem
  contains = [
    module.se_d4_requirement,
    module.se_d5_decomposition,
    module.se_d6_rtm,
    module.se_d9_module_structure,
    module.se_d13_measures_tree,
    module.se_d14_junction,
  ]
  cites = [source.systems_plan, source.workbench_plan]
}

# ---------------------------------------------------------------------------
# Realization modules for Version & Validation (7 leaf DPs)
# ---------------------------------------------------------------------------

module "version_cmd" {
  alias             = "M1"
  within            = module.adhcl_cli
  realizes          = [dp.version_handler]
  inputs            = ["Linker-injected main.buildVersion string, else the main module version from Go build information (defaulting to dev), and stdout io.Writer."]
  outputs           = ["Single line 'adhcl <VERSION>\\n' on stdout and exit code 0 or 1."]
  owns_state        = [state.build_version]
  dependencies      = []
  invariants        = ["Version handling never reads or discovers model files.", "An injected buildVersion takes precedence over Go build information.", "A missing or (devel) module version falls back to dev."]
  failure_behavior  = "Write 'adhcl: cannot deliver version: <err>' to stderr and return exit code 1 when writing to stdout fails."
  acceptance_checks = [fr.report_version.criterion.exact_version_line, scenario.v1_version_isolation]
  cites             = source.axiomatic_design_doc
}

module "source_admission" {
  alias             = "M2.1.1"
  within            = module.admission_subsystem
  realizes          = [dp.file_and_syntax_admission]
  inputs            = ["One CLI path selecting a .ad.hcl file, immediate core directory, or .ad.project.hcl manifest."]
  outputs           = ["Selected model.Source slices, completeness flags, syntax.Unit trees, and positioned input/parse findings."]
  owns_state        = [state.parsed_sources]
  dependencies      = []
  invariants        = ["Symbolic links resolve before containment and physical duplicate checks.", "No recursive directory scan or implicit manifest discovery occurs.", "Only literals, static traversals, and unary minus on numeric literals are admitted."]
  failure_behavior  = "Return positioned input_failure, duplicate_identity, or invalid_syntax findings without panicking or executing input; mark completeness false when any member fails."
  acceptance_checks = [fr.select_and_parse_source.criterion.exact_input_and_syntax_admission, scenario.v2_directory_merge_determinism, scenario.v3_invalid_syntax_and_refs, scenario.v12_symlink_escape]
  cites             = source.axiomatic_design_doc
}

module "schema_resolution" {
  alias             = "M2.1.2"
  within            = module.admission_subsystem
  realizes          = [dp.schema_and_graph_resolver]
  inputs            = ["Parsed core, manifest, and attachment syntax.Unit slices."]
  outputs           = ["Immutable model.Graph, model.Manifest, attachment envelopes, and schema/reference/hierarchy findings."]
  owns_state        = [state.resolved_graph]
  dependencies      = [module.source_admission]
  invariants        = ["Exactly one design root exists in a valid merged core.", "All typed traversals resolve to their exact target kind across merged files.", "The FR-DP hierarchy and module containment graphs are acyclic."]
  failure_behavior  = "Return nil Graph and exact invalid_structure, duplicate_identity, invalid_reference, invalid_hierarchy, or conflicting_ownership findings to block dependent stages."
  acceptance_checks = [fr.decode_and_resolve_graph.criterion.typed_graph_resolution, scenario.v3_invalid_syntax_and_refs]
  cites             = source.axiomatic_design_doc
}

module "snapshot_selector" {
  alias             = "M2.2"
  within            = module.validation_subsystem
  realizes          = [dp.snapshot_selector]
  inputs            = ["Resolved model.Graph and optional requested candidate and context IDs."]
  outputs           = ["Invocation-local read-only selection.Snapshot and any invalid_selection findings."]
  owns_state        = [state.active_snapshot]
  dependencies      = [module.schema_resolution]
  invariants        = ["Inactive alternatives remain stored in Graph and are never deleted.", "Missing ancestors are rejected rather than silently inserted.", "Mutually excluded contexts and disagreeing workloads fail with invalid_selection."]
  failure_behavior  = "Return nil Snapshot with positioned invalid_selection findings so core assessment is cleanly blocked."
  acceptance_checks = [fr.select_snapshot.criterion.coherent_snapshot_selection, scenario.v4_candidate_and_premise_selection]
  cites             = source.axiomatic_design_doc
}

module "core_assessment" {
  alias             = "M2.3"
  within            = module.validation_subsystem
  realizes          = [dp.core_assessment_engine]
  inputs            = ["Read-only selection.Snapshot."]
  outputs           = ["assessment.Result containing sibling scopes, master scope, candidate Wilson estimates, and core findings."]
  owns_state        = [state.core_assessment]
  dependencies      = [module.snapshot_selector]
  invariants        = ["Exact unknowns always override scoped cells defaults.", "Parent material effects and allocations stay flagged as unresolved_refinement without review input.", "Finite all-success trial samples retain two-sided Wilson uncertainty."]
  failure_behavior  = "Return complete findings and unresolved classifications without mutating Snapshot or panicking on rectangular, ambiguous, or cyclic scopes."
  acceptance_checks = [fr.assess_core.criterion.qualified_core_conclusions, scenario.v5_exact_unknown_over_default, scenario.v6_pairing_order_and_cycles, scenario.v9_profile_completeness_gates, scenario.v10_empirical_wilson_evidence]
  cites             = source.axiomatic_design_doc
}

module "local_owners" {
  alias             = "M2.4"
  within            = module.validation_subsystem
  realizes          = [dp.local_owner_registry]
  inputs            = ["Read-only selection.Snapshot (may be nil), decoded model.Manifest, and decoded attachment envelopes."]
  outputs           = ["Per-owner owners.OwnerResult slices, owner findings, and owner stage statuses."]
  owns_state        = [state.owner_assessments]
  dependencies      = [module.schema_resolution, module.snapshot_selector]
  invariants        = ["Only the three pinned built-in owners are trusted; unavailable owners fail with unavailable_owner.", "Binding and behavior owners report unknown with unavailable_external_input because no external probes exist.", "Owner processing never alters core assessment scopes or cells."]
  failure_behavior  = "Emit isolated owner findings (invalid_attachment, duplicate_binding, unavailable_owner) or blocked owner status when attachment parsing fails, preserving completed core results."
  acceptance_checks = [fr.assess_attachments.criterion.isolated_owner_outcomes, scenario.v7_invalid_required_attachment, scenario.v8_owner_isolation_change]
  cites             = source.axiomatic_design_doc
}

module "validation_delivery" {
  alias             = "M2.5"
  within            = module.validation_subsystem
  realizes          = [dp.validation_presenter]
  inputs            = ["validate.Request, buildVersion, selection findings, coreResult, ownerResults, and stdout io.Writer."]
  outputs           = ["Composed validate.Result including the admitted core sources, deterministic five-section text report on stdout, and exit code 0 or 1."]
  owns_state        = [state.composed_validation_result]
  dependencies      = [module.version_cmd, module.source_admission, module.schema_resolution, module.snapshot_selector, module.core_assessment, module.local_owners]
  invariants        = ["Profile selection maps diagnostic severities only without changing underlying truth or unresolved obligations.", "Findings sort stably by file, start line, start column, code, and subject.", "Exit code 0 requires every required stage complete, zero error findings, and successful stdout delivery."]
  failure_behavior  = "Write 'adhcl: cannot deliver validation report: <err>' to stderr and return exit code 1 on stdout write error without printing a success summary."
  acceptance_checks = [fr.deliver_validation_report.criterion.faithful_validation_delivery, scenario.v9_profile_completeness_gates, scenario.v11_usage_and_output_failures]
  cites             = source.axiomatic_design_doc
}

# ---------------------------------------------------------------------------
# Realization modules for Diagram outer stages and payload builders
# ---------------------------------------------------------------------------

module "diagram_cli" {
  alias             = "M3.1"
  within            = module.diagram_subsystem
  realizes          = [dp.diagram_arg_parser]
  inputs            = ["Raw CLI argument slice and buildVersion string."]
  outputs           = ["Parsed cli.Request (including Output path and requested context) or usage error with exit code 2."]
  owns_state        = [state.diagram_request]
  dependencies      = []
  invariants        = ["Diagram and validate use separate flag tables so validate -o remains a usage error.", "Options precede PATH, repeated flags are rejected, and -- permits dash-prefixed paths."]
  failure_behavior  = "Write usage error text to stderr and return exit code 2 without opening any input or output file."
  acceptance_checks = [fr.parse_diagram_request.criterion.valid_diagram_request_or_exit2, scenario.d8_diagram_cli_usage_errors]
  cites             = source.diagram_plan
}

module "diagram_bridge" {
  alias             = "M3.2"
  within            = module.diagram_subsystem
  realizes          = [dp.diagram_assessment_bridge]
  inputs            = ["Parsed cli.Request and stderr io.Writer."]
  outputs           = ["One validate.Result with non-nil Snapshot per operating context (unconditional plus each declared context) handed to diagram.Build, or the requested context's blocked text report on stderr."]
  owns_state        = [state.bridged_result]
  dependencies      = [module.diagram_cli, module.validation_delivery]
  invariants        = ["Diagram reuses validate.Run directly, once per operating context with the same profile and candidate, rather than running a second assessment of its own.", "A nil Snapshot for the requested context always routes diagnostics to stderr and returns exit code 1 before touching any output target."]
  failure_behavior  = "Render the requested context's blocked validation diagnostics to stderr via report.Render and return exit code 1 without invoking diagram.Build or modifying Output."
  acceptance_checks = [fr.bridge_validated_snapshot.criterion.shared_validation_assessment, scenario.d7_blocked_diagram_preserves_file, scenario.d10_diagram_with_errors_delivers, scenario.d11_diagram_manifest_directory_parity, scenario.d12_diagram_candidate_context, scenario.d13_diagram_per_context_snapshots]
  cites             = [source.diagram_plan, source.workbench_plan]
}

module "records_projection" {
  alias             = "M3.3.1"
  within            = module.diagram_view_subsystem
  realizes          = [dp.model_records_projector]
  inputs            = ["Completed validate.Result with non-nil Snapshot and its resolved model.Graph."]
  outputs           = ["JSON-tagged record structs for every declared record kind with inherited needs and candidate feasibility, hierarchy numbers, and active and leaf FR and DP ID sets."]
  owns_state        = [state.model_records_payload]
  dependencies      = [module.diagram_bridge]
  invariants        = ["Pure function performing zero I/O and holding no global mutable state.", "References stay as IDs; no link is invented, and inherited needs and feasibility are taken from the assessment package.", "Record and key order is stable and independent of Go map iteration order."]
  failure_behavior  = "Return an explicit error if Snapshot or Graph is nil; never panic on absent optional blocks."
  acceptance_checks = [fr.project_model_records.criterion.faithful_record_projection, scenario.d1_diagram_stdout_and_workbench, scenario.d11_diagram_manifest_directory_parity]
  cites             = [source.diagram_plan, source.workbench_plan]
}

module "context_snapshots" {
  alias             = "M3.3.2"
  within            = module.diagram_view_subsystem
  realizes          = [dp.context_snapshot_builder]
  inputs            = ["One validate.Result per operating context and the projected records."]
  outputs           = ["One JSON-tagged snapshot per context holding matrices, classifications, cycles, junction kinds, design orders, cell counts, build stages, one-influence trials, impacts, verified criteria, and findings and counts, and one availability entry per context."]
  owns_state        = [state.context_snapshots]
  dependencies      = [module.diagram_bridge, module.records_projection]
  invariants        = ["Matrices read cells through the assessment accessor so ? unknowns never become 0.", "Junction kinds derive strictly from scope classification (uncoupled S, decoupled C, coupled F, unresolved ?).", "Each snapshot equals the assessment of exactly one context."]
  failure_behavior  = "Return an explicit error if a context's Snapshot is nil; never panic on empty scopes or absent findings."
  acceptance_checks = [fr.build_context_snapshots.criterion.one_derived_snapshot_per_context, scenario.d13_diagram_per_context_snapshots, scenario.d3_diagram_byte_determinism, scenario.w2_matrix_unknown_cells_preserved, scenario.w3_payload_shape_change]
  cites             = [source.diagram_plan, source.systems_plan, source.workbench_plan]
}

module "navigation_guide" {
  alias             = "M3.3.3"
  within            = module.diagram_view_subsystem
  realizes          = [dp.navigation_guide_builder]
  inputs            = ["The active validate.Result with its graph and active sets, projected leaf IDs, context snapshots and availability entries, the parsed request, and the tool version."]
  outputs           = ["Navigation presets, guide text for finding codes, junctions, and classifications, default context, tool version, profile, and candidate."]
  owns_state        = [state.navigation_presets]
  dependencies      = [module.version_cmd, module.diagram_cli, module.diagram_bridge, module.records_projection, module.context_snapshots]
  invariants        = ["Presets derive from the model and snapshots only; no model-specific name or count is hard-coded.", "Every diagnostic code, junction, and classification has guide text.", "A blocked context keeps its entry and names the reason."]
  failure_behavior  = "Emit an empty branch list and no single-FR focus when the model has no FR branches or leaf FRs, without panicking."
  acceptance_checks = [fr.build_navigation_presets.criterion.generalized_navigation_presets, scenario.d14_diagram_navigation_presets]
  cites             = source.workbench_plan
}

module "source_texts" {
  alias             = "M3.3.4"
  within            = module.diagram_view_subsystem
  realizes          = [dp.source_text_projector]
  inputs            = ["The admitted core sources of the active validate.Result and the input-relative naming rule of the records projection."]
  outputs           = ["One JSON-tagged file and text record per selected core file, sorted by file name."]
  owns_state        = [state.source_texts_payload]
  dependencies      = [module.diagram_bridge, module.validation_delivery, module.records_projection]
  invariants        = ["Pure function performing zero I/O; the text is the admitted bytes, never a second read of the file.", "Each file name equals the file field of the records that the file declares.", "Order is by file name and independent of Go map iteration order."]
  failure_behavior  = "Emit an empty list when the result exposes no sources; a completed assessment always exposes the core files that declare its records."
  acceptance_checks = [fr.project_source_texts.criterion.assessed_source_texts, scenario.d15_payload_source_texts]
  cites             = source.workbench_source_and_theme
}

# ---------------------------------------------------------------------------
# Realization modules for the workbench renderer (client script and embedder)
# ---------------------------------------------------------------------------

module "payload_embedding" {
  alias             = "M3.4.1"
  within            = module.diagram_renderer
  realizes          = [dp.payload_embedder]
  inputs            = ["Finished payload value, tool version, embedded workbench.html.tmpl, workbench.css, the client scripts of assets/js, and target io.Writer."]
  outputs           = ["One self-contained HTML document byte stream with the escaped JSON payload element."]
  owns_state        = [state.embedded_payload_document, state.rendered_html_bytes]
  dependencies      = [module.version_cmd, module.records_projection, module.context_snapshots, module.navigation_guide, module.source_texts]
  invariants        = ["The JSON element escapes <, >, &, U+2028, and U+2029 so no model string can end the element.", "Output loads nothing from outside itself, its only outside addresses are the fixed reading links of the guide, and it holds no timestamps, yielding identical bytes for identical payloads.", "The document carries a noscript notice and the generator meta tag with the tool version."]
  failure_behavior  = "Return the encoding or writer error to the caller so partial HTML is never delivered."
  acceptance_checks = [fr.embed_workbench_payload.criterion.deterministic_escaped_payload_document, fr.render_diagram_html.criterion.self_contained_escaped_accessible_page, scenario.d3_diagram_byte_determinism, scenario.d9_diagram_xss_escaping]
  cites             = [source.diagram_plan, source.workbench_plan]
}

module "workbench_shell" {
  alias             = "M3.4.2"
  within            = module.diagram_renderer
  realizes          = [dp.workbench_shell]
  inputs            = ["Parsed embedded payload, navigation presets, the registry entries of the views, and keyboard and pointer events."]
  outputs           = ["Section and tab bars, hash route with history, search results, reading panel, guide dialog, context switcher, assessed-JSON export, and print layout."]
  owns_state        = [state.workbench_shell_state]
  dependencies      = [module.payload_embedding, module.navigation_guide]
  invariants        = ["The section and tab bars and the number shortcuts are built from one table of view IDs and a view registry; the shell reaches a view only through its registry entry and never reads view internals.", "The hash route restores the tab and the selection.", "The shell indexes and filters payload facts and derives no design fact."]
  failure_behavior  = "Open the overview when the address names a tab that the page does not offer, drop a selection that the payload does not hold, and use the default context for a context without a snapshot. A payload that cannot be parsed stops the script, and only the static header remains."
  acceptance_checks = [fr.render_workbench_shell.criterion.keyboard_navigable_shell, scenario.w1_workbench_keyboard_and_routing, scenario.se_browser_reflow_and_contrast]
  cites             = source.workbench_plan
}

module "workbench_views" {
  alias             = "M3.4.3"
  within            = module.diagram_renderer
  realizes          = [dp.workbench_views]
  inputs            = ["Active context snapshot, payload records, navigation presets, and shell services."]
  outputs           = ["Overview, need map, what each need gets, decisions, build order, what-if, scenarios, findings, the matrices needs to FRs, FRs to DPs, and DPs to PVs, and premises."]
  owns_state        = [state.workbench_view_state]
  dependencies      = [module.payload_embedding, module.workbench_shell, module.navigation_guide]
  invariants        = ["Every filter option comes from the records or the navigation presets.", "An unknown effect is marked unknown and an unwritten pair stays empty; neither is shown as no effect.", "Classifications, orders, stages, trials, and verified criteria equal the payload values."]
  failure_behavior  = "Offer no tab for a view whose source records are absent, and name each absent record kind in the overview."
  acceptance_checks = [fr.render_workbench_views.criterion.payload_faithful_views, scenario.d1_diagram_stdout_and_workbench, scenario.w2_matrix_unknown_cells_preserved]
  cites             = source.workbench_plan
}

module "source_panel" {
  alias             = "M3.4.5"
  within            = module.diagram_renderer
  realizes          = [dp.source_panel]
  inputs            = ["Payload source texts, the selected record with its file and line range, and keyboard and pointer events."]
  outputs           = ["A panel beside the view with the numbered text of one core file, the selected record's lines highlighted and scrolled into view, names that lead to their records, and a file picker."]
  owns_state        = [state.source_panel_state]
  dependencies      = [module.payload_embedding, module.workbench_shell, module.records_projection, module.source_texts]
  invariants        = ["Every character of source text passes the one HTML escaping function before it reaches the page.", "The highlighted lines are exactly the start to end lines of the record.", "Escape closes the panel before it clears the selection."]
  failure_behavior  = "Keep the shown file, highlight nothing, and say that the spec has no block for the selection when the selection has no source location."
  acceptance_checks = [fr.show_record_source.criterion.record_source_panel, scenario.w4_record_source_panel]
  cites             = source.workbench_source_and_theme
}

module "color_theme" {
  alias             = "M3.4.6"
  within            = module.diagram_renderer
  realizes          = [dp.color_theme_switcher]
  inputs            = ["The saved theme choice in browser storage, the prefers-color-scheme media query, and pointer and keyboard activation of the theme switch."]
  outputs           = ["The data-theme attribute on the document root, the light or dark token values, the aria-pressed state of the switch, and resolved token colors for canvas drawings."]
  owns_state        = [state.color_theme_state]
  dependencies      = [module.payload_embedding, module.workbench_shell]
  invariants        = ["Both themes define the same tokens, and every text and background token pair that the page uses meets 4.5:1 contrast in each.", "No color literal exists outside the two token sets.", "Printing uses the light tokens."]
  failure_behavior  = "When browser storage is unavailable, keep the chosen theme for the open page only and follow prefers-color-scheme on the next load."
  acceptance_checks = [fr.switch_color_theme.criterion.two_readable_themes, scenario.w6_color_theme_switch]
  cites             = source.workbench_source_and_theme
}

# ---------------------------------------------------------------------------
# Realization modules for Systems Engineering primitives and canvas (3 leaf DPs)
# ---------------------------------------------------------------------------

module "se_text" {
  alias             = "M3.4.4.1"
  within            = module.systems_subsystem
  realizes          = [dp.se_text_catalog]
  inputs            = ["Diagram key (one of the six kept diagrams)."]
  outputs           = ["Fixed plain-English About blocks (What, How, Who)."]
  owns_state        = [state.se_text_table]
  dependencies      = []
  invariants        = ["All six diagrams have non-empty What, How, and Who plain-English entries.", "Fixed text never claims SysML conformance or XMI interchange."]
  failure_behavior  = "A key without an entry raises a script error when its tab is drawn; the keys are the fixed IDs of the six tabs."
  acceptance_checks = [fr.se_diagram_explanations.criterion.complete_six_about_entries, scenario.se_text_coverage]
  cites             = source.systems_plan
}

module "se_layouts" {
  alias             = "M3.4.4.2"
  within            = module.systems_subsystem
  realizes          = [dp.se_layout_engines]
  inputs            = ["Abstract tree nodes or laned box-and-edge graph definitions."]
  outputs           = ["Deterministic integer-coordinate tree and graph drawing structures."]
  owns_state        = [state.se_layout_primitives]
  dependencies      = []
  invariants        = ["No two placed boxes overlap in either layout.", "Every routed edge begins on its source box border and terminates on its target box border.", "All coordinates are deterministic integers."]
  failure_behavior  = "The graph layout returns an empty drawing when no lane has an item; the tree layout needs one root, and a builder without a root asks for no layout."
  acceptance_checks = [fr.se_geometric_layouts.criterion.non_overlapping_connected_geometry, scenario.se_layout_geometry_invariants]
  cites             = source.systems_plan
}

module "se_canvas" {
  alias             = "M3.4.4.4"
  within            = module.systems_subsystem
  realizes          = [dp.se_canvas_controller]
  inputs            = ["Drawing specifications from the six builders, the text catalog, layout bounds, and shell services."]
  outputs           = ["One tab with its explanation per diagram, pan and zoom viewport, fit-to-view, gap cards, and PNG export."]
  owns_state        = [state.se_canvas_state]
  dependencies      = [module.workbench_shell, module.se_text, module.se_layouts, module.se_d4_requirement, module.se_d5_decomposition, module.se_d6_rtm, module.se_d9_module_structure, module.se_d13_measures_tree, module.se_d14_junction]
  invariants        = ["Each diagram has at most one tab, reachable by keyboard.", "Pan, zoom, and fit-to-view are available by pointer and keyboard.", "Export makes no network request and draws only what is visible on the canvas."]
  failure_behavior  = "Offer no tab for a diagram without source records, show a gap card when a filter leaves nothing to draw, and keep the other tabs usable."
  acceptance_checks = [fr.se_diagram_canvas.criterion.usable_diagram_canvas, scenario.se_canvas_navigation_and_export]
  cites             = source.workbench_plan
}

# ---------------------------------------------------------------------------
# Realization modules for the six kept SE diagrams
# ---------------------------------------------------------------------------

module "se_d4_requirement" {
  alias             = "M_D4"
  within            = module.se_builders_subsystem
  realizes          = [dp.se_d4_requirement_builder]
  inputs            = ["Payload requirement, DP, criterion, scenario, constraint, and need records, inherited needs, snapshot cycles and verified criteria, focus presets, the payload indexes of the shell, and the graph layout."]
  outputs           = ["Requirement graph drawing specification for the selected focus."]
  owns_state        = [state.se_d4_view]
  dependencies      = [module.payload_embedding, module.workbench_shell, module.records_projection, module.context_snapshots, module.navigation_guide, module.se_layouts]
  invariants        = ["Every arrow corresponds to a typed schema reference or an inherited need in the payload.", "FRs lacking needs, criteria, or DPs and criteria lacking checks emit dashed Missing stub boxes.", "The coupled-cycle focus is offered only when the active snapshot reports a cycle."]
  failure_behavior  = "Offer no tab when the model has no active FRs."
  acceptance_checks = [fr.se_d4_requirement_diagram.criterion.d4_declared_requirement_arrows, scenario.se_d4_d14_graphs]
  cites             = [source.systems_plan, source.workbench_plan]
}

module "se_d5_decomposition" {
  alias             = "M_D5"
  within            = module.se_builders_subsystem
  realizes          = [dp.se_d5_decomposition_builder]
  inputs            = ["Payload needs, FRs, DPs, PVs, and modules, the snapshot order of each scope, and the selection."]
  outputs           = ["Zigzag rows of the opened levels, their arrows, and the walk from a need to the selected part."]
  owns_state        = [state.se_d5_view]
  dependencies      = [module.payload_embedding, module.workbench_shell, module.records_projection, module.context_snapshots]
  invariants        = ["Each FR stands beside the DP that controls it, in the snapshot order of its scope.", "An FR without a DP is named as a gap."]
  failure_behavior  = "Return an empty drawing when no FR hierarchy exists."
  acceptance_checks = [fr.se_d5_decomposition_tree.criterion.d5_mirrored_zigzag_tree, scenario.se_d5_d9_d13_trees]
  cites             = [source.systems_plan, source.workbench_plan]
}

module "se_d6_rtm" {
  alias             = "M_D6"
  within            = module.se_builders_subsystem
  realizes          = [dp.se_d6_rtm_builder]
  inputs            = ["Payload FRs, criteria, effective needs, stakeholders, leaf realizations, scenarios, and snapshot verified criteria and evidence."]
  outputs           = ["One table row per active DP, the criterion-level CSV rows, and the counts of parts without a place in the code."]
  owns_state        = [state.se_d6_view]
  dependencies      = [module.payload_embedding, module.workbench_shell, module.records_projection, module.context_snapshots]
  invariants        = ["Every active DP receives a row, and every criterion and criterion-less FR of the shown branch receives a CSV row.", "A missing link displays Not written, and a check never implies a test pass."]
  failure_behavior  = "Offer no tab when no active DPs exist."
  acceptance_checks = [fr.se_d6_rtm.criterion.d6_criterion_traceability, scenario.se_d6_rtm_table]
  cites             = [source.systems_plan, source.workbench_plan]
}

module "se_d9_module_structure" {
  alias             = "M_D9"
  within            = module.se_builders_subsystem
  realizes          = [dp.se_d9_module_structure_builder]
  inputs            = ["Payload module records with contains, within, and dependency links, payload flows, and the selection."]
  outputs           = ["Containment boxes, dependency arrows, and numbered flow steps."]
  owns_state        = [state.se_d9_view]
  dependencies      = [module.payload_embedding, module.workbench_shell, module.records_projection]
  invariants        = ["Every box matches an authored contains or within relation and every arrow an authored dependency.", "No connector lines are inferred from free-text inputs or outputs."]
  failure_behavior  = "Offer no tab when the model has no modules."
  acceptance_checks = [fr.se_d9_module_structure.criterion.d9_exact_module_containment, scenario.se_d5_d9_d13_trees]
  cites             = [source.systems_plan, source.workbench_plan]
}

module "se_d13_measures_tree" {
  alias             = "M_D13"
  within            = module.se_builders_subsystem
  realizes          = [dp.se_d13_measures_tree_builder]
  inputs            = ["Payload FR criteria with criterion.allocated_from edges, the order, conditions, and verified criteria of the active snapshot, the payload indexes of the shell, and the tree layout."]
  outputs           = ["Criterion hierarchy drawing specification."]
  owns_state        = [state.se_d13_view]
  dependencies      = [module.payload_embedding, module.workbench_shell, module.records_projection, module.context_snapshots, module.se_layouts]
  invariants        = ["Every edge between criteria matches an exact criterion.allocated_from reference.", "Qualitative criteria without metric/op/value are tagged Not measurable."]
  failure_behavior  = "Offer no tab when no criteria apply, and show a gap card when the filter for criteria without a check leaves none."
  acceptance_checks = [fr.se_d13_measures_tree.criterion.d13_exact_allocation_tree, scenario.se_d5_d9_d13_trees]
  cites             = [source.systems_plan, source.workbench_plan]
}

module "se_d14_junction" {
  alias             = "M_D14"
  within            = module.se_builders_subsystem
  realizes          = [dp.se_d14_junction_builder]
  inputs            = ["Snapshot junction kinds and scope members, payload records, the junction and classification meanings of the guide text, the payload indexes of the shell, and the tree layout."]
  outputs           = ["S/C/F/? scope composition drawing specification and junction table rows."]
  owns_state        = [state.se_d14_view]
  dependencies      = [module.payload_embedding, module.workbench_shell, module.records_projection, module.context_snapshots, module.navigation_guide, module.se_layouts]
  invariants        = ["Junction kinds are displayed exactly as delivered in the snapshot and never derived in the client.", "Unresolved scopes link to their matrix in the FRs to DPs view."]
  failure_behavior  = "Offer no tab when no assessed scope has a DP."
  acceptance_checks = [fr.se_d14_module_junction.criterion.d14_classification_derived_junctions, scenario.se_d4_d14_graphs]
  cites             = [source.systems_plan, source.workbench_plan]
}

module "diagram_sink" {
  alias             = "M3.5"
  within            = module.diagram_subsystem
  realizes          = [dp.buffered_diagram_sink]
  inputs            = ["Complete buffered HTML byte slice, optional Output file path, and stdout io.Writer."]
  outputs           = ["Delivered HTML on stdout or atomically replaced Output file."]
  owns_state        = [state.delivered_diagram_output]
  dependencies      = [module.diagram_cli]
  invariants        = ["When Output is set, bytes write to a same-directory temporary file with preserved mode (or 0644 for new files) before atomic os.Rename.", "Missing parent directories are never created implicitly.", "Existing Output files remain unmodified if writing, chmod, close, or rename fails."]
  failure_behavior  = "Remove any temporary file via defer os.Remove, return a path-qualified error, and exit 1."
  acceptance_checks = [fr.deliver_diagram_bytes.criterion.atomic_buffered_delivery, scenario.d2_diagram_output_flags, scenario.d4_diagram_overwrite_permissions, scenario.d5_diagram_missing_parent_dir, scenario.d6_diagram_stdout_failure]
  cites             = source.diagram_plan
}

# ---------------------------------------------------------------------------
# Runtime execution flows (three CLI subcommands and the browser session)
# ---------------------------------------------------------------------------

flow "version_command" {
  owner  = module.adhcl_cli
  input  = "CLI invocation 'adhcl version' with injected main.buildVersion."
  output = "Single version line on stdout and exit code 0 (or 1 on write failure)."
  steps  = [module.version_cmd]
  cites  = source.axiomatic_design_doc
}

flow "validate_command" {
  owner  = module.validation_subsystem
  input  = "CLI invocation 'adhcl validate [--profile ...] [--candidate ...] [--context ...] [--] PATH'."
  output = "Qualified five-section text validation report on stdout and exit code 0, 1, or 2."
  steps = [
    module.source_admission,
    module.schema_resolution,
    module.snapshot_selector,
    [module.core_assessment, module.local_owners],
    module.validation_delivery,
  ]
  cites = source.axiomatic_design_doc
}

flow "diagram_command" {
  owner  = module.diagram_subsystem
  input  = "CLI invocation 'adhcl diagram [--profile ...] [--candidate ...] [--context ...] [-o FILE] [--] PATH'."
  output = "Self-contained interactive workbench page on stdout or atomically replaced FILE, or the requested context's blocked report on stderr."
  steps = [
    module.diagram_cli,
    module.diagram_bridge,
    module.records_projection,
    module.context_snapshots,
    module.navigation_guide,
    module.source_texts,
    module.payload_embedding,
    module.diagram_sink,
  ]
  cites = [source.diagram_plan, source.workbench_plan]
}

flow "workbench_session" {
  owner  = module.diagram_renderer
  input  = "A delivered workbench page opened in a browser with JavaScript enabled."
  output = "Interactive overview, the Product, Engineering, and Axiomatic Design sections with six SE diagrams, and the source panel in the light or the dark theme, rendered from the embedded payload without network requests."
  steps = [
    module.color_theme,
    module.workbench_shell,
    [module.workbench_views, module.se_text, module.se_layouts, module.source_panel],
    [
      module.se_d4_requirement,
      module.se_d5_decomposition,
      module.se_d6_rtm,
      module.se_d9_module_structure,
      module.se_d13_measures_tree,
      module.se_d14_junction,
    ],
    module.se_canvas,
  ]
  cites = source.workbench_plan
}
