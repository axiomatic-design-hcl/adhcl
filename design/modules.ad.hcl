# Logical module structure (composite subsystem hierarchy and 31 realization
# modules with full architecture-profile contracts) and runtime command flows.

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
  cites    = source.diagram_plan
}

module "diagram_view_subsystem" {
  alias    = "M3.3"
  within   = module.diagram_subsystem
  contains = [module.core_tab_views, module.trace_map, module.systems_subsystem]
  cites    = [source.diagram_plan, source.systems_plan]
}

module "systems_subsystem" {
  alias    = "M3.3.3"
  within   = module.diagram_view_subsystem
  contains = [module.se_text, module.se_grid, module.se_layouts, module.se_builders_subsystem, module.se_index]
  cites    = source.systems_plan
}

module "se_builders_subsystem" {
  alias  = "M3.3.3.4"
  within = module.systems_subsystem
  contains = [
    module.se_d1_dmm,
    module.se_d2_dsm,
    module.se_d3_mdm,
    module.se_d4_requirement,
    module.se_d5_decomposition,
    module.se_d6_rtm,
    module.se_d7_vcrm,
    module.se_d8_allocation,
    module.se_d9_module_structure,
    module.se_d10_n2,
    module.se_d11_propagation,
    module.se_d12_trade_study,
    module.se_d13_measures_tree,
    module.se_d14_junction,
  ]
  cites = source.systems_plan
}

# ---------------------------------------------------------------------------
# Realization modules for Version & Validation (7 leaf DPs)
# ---------------------------------------------------------------------------

module "version_cmd" {
  alias             = "M1"
  within            = module.adhcl_cli
  realizes          = [dp.version_handler]
  inputs            = ["Linker-injected main.buildVersion string (defaulting to dev) and stdout io.Writer."]
  outputs           = ["Single line 'adhcl <VERSION>\\n' on stdout and exit code 0 or 1."]
  owns_state        = [state.build_version]
  dependencies      = []
  invariants        = ["Version handling never reads or discovers model files.", "Empty buildVersion falls back to dev."]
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
  outputs           = ["Composed validate.Result, deterministic five-section text report on stdout, and exit code 0 or 1."]
  owns_state        = [state.composed_validation_result]
  dependencies      = [module.version_cmd, module.source_admission, module.schema_resolution, module.snapshot_selector, module.core_assessment, module.local_owners]
  invariants        = ["Profile selection maps diagnostic severities only without changing underlying truth or unresolved obligations.", "Findings sort stably by file, start line, start column, code, and subject.", "Exit code 0 requires every required stage complete, zero error findings, and successful stdout delivery."]
  failure_behavior  = "Write 'adhcl: cannot deliver validation report: <err>' to stderr and return exit code 1 on stdout write error without printing a success summary."
  acceptance_checks = [fr.deliver_validation_report.criterion.faithful_validation_delivery, scenario.v9_profile_completeness_gates, scenario.v11_usage_and_output_failures]
  cites             = source.axiomatic_design_doc
}

# ---------------------------------------------------------------------------
# Realization modules for Diagram outer stages & core views (6 leaf DPs)
# ---------------------------------------------------------------------------

module "diagram_cli" {
  alias             = "M3.1"
  within            = module.diagram_subsystem
  realizes          = [dp.diagram_arg_parser]
  inputs            = ["Raw CLI argument slice and buildVersion string."]
  outputs           = ["Parsed cli.Request (including Output path) or usage error with exit code 2."]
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
  outputs           = ["Validated validate.Result with non-nil Snapshot handed to diagram.Build, or blocked text report on stderr."]
  owns_state        = [state.bridged_result]
  dependencies      = [module.diagram_cli, module.validation_delivery]
  invariants        = ["Diagram reuses validate.Run directly rather than running a second assessment.", "A nil Snapshot always routes diagnostics to stderr and returns exit code 1 before touching any output target."]
  failure_behavior  = "Render blocked validation diagnostics to stderr via report.Render and return exit code 1 without invoking diagram.Build or modifying Output."
  acceptance_checks = [fr.bridge_validated_snapshot.criterion.shared_validation_assessment, scenario.d7_blocked_diagram_preserves_file, scenario.d10_diagram_with_errors_delivers, scenario.d11_diagram_manifest_directory_parity, scenario.d12_diagram_candidate_context]
  cites             = source.diagram_plan
}

module "core_tab_views" {
  alias             = "M3.3.1"
  within            = module.diagram_view_subsystem
  realizes          = [dp.core_views_builder]
  inputs            = ["Completed validate.Result with non-nil Snapshot."]
  outputs           = ["Shared builder lookup indexes and plain view structs for Start, Business, Product, Architecture, Engineering, Risks, and Guide tabs."]
  owns_state        = [state.core_view_model]
  dependencies      = [module.version_cmd, module.diagram_bridge]
  invariants        = ["Pure function performing zero I/O and holding no global mutable state.", "Every declared record receives at most one home-row anchor, and absent sections render one gap tag.", "Matrices read cells through Matrix.Cell so ? unknowns never become 0."]
  failure_behavior  = "Return an explicit error if Snapshot or Graph is nil; never panic on absent optional blocks."
  acceptance_checks = [fr.build_core_tab_views.criterion.complete_core_tab_views, scenario.d1_diagram_stdout_and_tabs, scenario.d11_diagram_manifest_directory_parity]
  cites             = [source.diagram_plan, source.systems_plan]
}

module "trace_map" {
  alias             = "M3.3.2"
  within            = module.diagram_view_subsystem
  realizes          = [dp.trace_map_builder]
  inputs            = ["validate.Result, master assessment.Impact slice, effective needs map, and DefaultImpact DP ID."]
  outputs           = ["Deterministic integer-coordinate TraceMap SVG geometry and per-DP highlight links."]
  owns_state        = [state.trace_map_geometry]
  dependencies      = [module.core_tab_views]
  invariants        = ["No two boxes overlap in any column and every link starts and ends on box borders.", "Cross-influence curves render only for the selected or default impact DP.", "Coordinates are deterministic integers independent of Go map iteration order."]
  failure_behavior  = "Emit an empty TraceMap when no active leaf FRs or DPs exist without panicking."
  acceptance_checks = [fr.build_trace_map.criterion.readable_deterministic_trace_map, scenario.d3_diagram_byte_determinism, scenario.se_trace_map_contrast_and_edges]
  cites             = [source.diagram_plan, source.systems_plan]
}

module "diagram_renderer" {
  alias        = "M3.4"
  within       = module.diagram_subsystem
  realizes     = [dp.embedded_html_renderer]
  inputs       = ["Plain diagram.Page struct, embedded templates/CSS/JS assets, and target io.Writer."]
  outputs      = ["Self-contained, context-escaped, WCAG 2.2 AA HTML byte stream."]
  owns_state   = [state.rendered_html_bytes]
  dependencies = [module.core_tab_views, module.trace_map, module.se_text, module.se_grid, module.se_layouts, module.se_index, module.se_d1_dmm, module.se_d2_dsm, module.se_d3_mdm, module.se_d4_requirement, module.se_d5_decomposition, module.se_d6_rtm, module.se_d7_vcrm, module.se_d8_allocation, module.se_d9_module_structure, module.se_d10_n2, module.se_d11_propagation, module.se_d12_trade_study, module.se_d13_measures_tree, module.se_d14_junction]
  invariants   = ["All model text is escaped by html/template; template.HTML is never called on unescaped model text.", "Output contains zero external network links, fonts, or timestamps, yielding identical bytes for identical Page inputs.", "All tabs remain readable without JavaScript and reflow within 390 px and 1280 px viewports at >= 4.5:1 text contrast."]
  failure_behavior  = "Return the template or writer error to the caller so partial HTML is never delivered."
  acceptance_checks = [fr.render_diagram_html.criterion.self_contained_escaped_accessible_page, scenario.d3_diagram_byte_determinism, scenario.d9_diagram_xss_escaping, scenario.se_browser_reflow_and_contrast]
  cites             = [source.diagram_plan, source.systems_plan]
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
# Realization modules for Systems Engineering primitives & index (4 leaf DPs)
# ---------------------------------------------------------------------------

module "se_text" {
  alias             = "M3.3.3.1"
  within            = module.systems_subsystem
  realizes          = [dp.se_text_catalog]
  inputs            = ["Diagram number (D1-D14) or glossary lookup."]
  outputs           = ["Fixed plain-English About blocks (What, How, Who), DiagramInfo metadata, and SETerm glossary entries."]
  owns_state        = [state.se_text_table]
  dependencies      = []
  invariants        = ["All fourteen diagrams D1-D14 have non-empty What, How, and Who plain-English entries.", "Fixed text never claims SysML conformance or XMI interchange."]
  failure_behavior  = "Return zero-value lookup structs for unknown IDs without panicking."
  acceptance_checks = [fr.se_diagram_explanations.criterion.complete_fourteen_about_entries, scenario.se_text_and_index_coverage]
  cites             = source.systems_plan
}

module "se_grid" {
  alias             = "M3.3.3.2"
  within            = module.systems_subsystem
  realizes          = [dp.se_grid_matrix_primitive]
  inputs            = ["Row headers, column headers, cell values, symbol constants, and branch labels."]
  outputs           = ["One or more accessible GridMatrix parts split at > 40 rows or > 40 columns by top-level branch."]
  owns_state        = [state.se_grid_primitives]
  dependencies      = []
  invariants        = ["guardGrid preserves every row, column, and cell when splitting oversized matrices.", "Cell classes reuse x, off, zero, and unk without turning ? into 0."]
  failure_behavior  = "Return an empty slice or single unsplit GridMatrix for empty inputs without panicking."
  acceptance_checks = [fr.se_accessible_matrix_grid.criterion.lossless_accessible_grid_guard, scenario.se_grid_size_guard_split]
  cites             = source.systems_plan
}

module "se_layouts" {
  alias             = "M3.3.3.3"
  within            = module.systems_subsystem
  realizes          = [dp.se_layout_engines]
  inputs            = ["Abstract tree nodes or laned box-and-edge graph definitions."]
  outputs           = ["Deterministic integer-coordinate SVG layout structs (TreeDrawing, GraphDrawing)."]
  owns_state        = [state.se_layout_primitives]
  dependencies      = []
  invariants        = ["No two placed boxes overlap in either layoutTree or layoutGraph.", "Every routed edge begins on its source box border and terminates on its target box border.", "All coordinates are deterministic integers."]
  failure_behavior  = "Return empty drawings for empty node inputs without panicking."
  acceptance_checks = [fr.se_geometric_layouts.criterion.non_overlapping_connected_geometry, scenario.se_layout_geometry_invariants]
  cites             = source.systems_plan
}

module "se_index" {
  alias        = "M3.3.3.5"
  within       = module.systems_subsystem
  realizes     = [dp.se_tab_index]
  inputs       = ["DiagramInfo catalog, tabDefinitions, and all fourteen built SE diagram views."]
  outputs      = ["Systems.Cards (14 index cards with HasData and HomeTitle) and Systems.Symbols dynamic legend."]
  owns_state   = [state.se_tab_index_state]
  dependencies = [module.core_tab_views, module.se_text, module.se_d1_dmm, module.se_d2_dsm, module.se_d3_mdm, module.se_d4_requirement, module.se_d5_decomposition, module.se_d6_rtm, module.se_d7_vcrm, module.se_d8_allocation, module.se_d9_module_structure, module.se_d10_n2, module.se_d11_propagation, module.se_d12_trade_study, module.se_d13_measures_tree, module.se_d14_junction]
  invariants   = ["Exactly fourteen index cards are emitted in D1-D14 order.", "D1, D6, D11, and D14 link to their home tabs while the other ten link to se-dN anchors on the Systems tab.", "The symbol legend lists only symbols actually emitted by active GridMatrix views."]
  failure_behavior  = "Mark HasData false for any empty view so gap cards remain navigable from the index."
  acceptance_checks = [fr.se_diagram_index.criterion.complete_se_tab_index, scenario.se_text_and_index_coverage]
  cites             = source.systems_plan
}

# ---------------------------------------------------------------------------
# Realization modules for the 14 individual SE diagrams (D1-D14)
# ---------------------------------------------------------------------------

module "se_d1_dmm" {
  alias             = "M_D1"
  within            = module.se_builders_subsystem
  realizes          = [dp.se_d1_dmm_builder]
  inputs            = ["page.Matrices from core_tab_views."]
  outputs           = ["masterMatrix view wrapper exposing D1 HasData and Architecture-tab master matrix reference."]
  owns_state        = [state.se_d1_view]
  dependencies      = [module.core_tab_views]
  invariants        = ["D1 never duplicates or diverges from the architecture tab's master matrix.", "Design-order sorting and ? unknown cells are preserved identically."]
  failure_behavior  = "Report HasData false when no master scope exists, rendering the documented gap message."
  acceptance_checks = [fr.se_d1_dmm.criterion.d1_equals_master_matrix, scenario.se_d1_d2_d3_matrices]
  cites             = source.systems_plan
}

module "se_d2_dsm" {
  alias             = "M_D2"
  within            = module.se_builders_subsystem
  realizes          = [dp.se_d2_dsm_builder]
  inputs            = ["Assessed master ScopeResult, pairing findings, coupling records, and GridMatrix helpers."]
  outputs           = ["DSMView holding guarded DP x DP GridMatrix parts, cycle blocks, and pairing-finding codes."]
  owns_state        = [state.se_d2_view]
  dependencies      = [module.core_tab_views, module.se_grid]
  invariants        = ["DSM is built only when a unique master pairing exists; no pairing is invented.", "Cycle blocks match ScopeResult.Cycles exactly."]
  failure_behavior  = "Return empty Parts with PairingFindings populated so the template shows the unpaired gap card."
  acceptance_checks = [fr.se_d2_dsm.criterion.d2_faithful_dsm, scenario.se_d1_d2_d3_matrices]
  cites             = source.systems_plan
}

module "se_d3_mdm" {
  alias             = "M_D3"
  within            = module.se_builders_subsystem
  realizes          = [dp.se_d3_mdm_builder]
  inputs            = ["Builder indexes, effective needs, master matrix, core declarations, and GridMatrix helpers."]
  outputs           = ["MDMView holding the domain summary count grid and per-domain-pair detail GridMatrix blocks."]
  owns_state        = [state.se_d3_view]
  dependencies      = [module.core_tab_views, module.se_grid]
  invariants        = ["Every summary grid cell equals the exact mark count in its detail block.", "Domain pairs with no schema field are never drawn."]
  failure_behavior  = "Emit gap blocks for absent block kinds (such as PVs) without dropping the summary grid."
  acceptance_checks = [fr.se_d3_mdm.criterion.d3_accurate_mdm_counts, scenario.se_d1_d2_d3_matrices]
  cites             = source.systems_plan
}

module "se_d4_requirement" {
  alias             = "M_D4"
  within            = module.se_builders_subsystem
  realizes          = [dp.se_d4_requirement_builder]
  inputs            = ["Core requirement/DP/criterion/scenario/constraint records, effective needs, and layoutGraph."]
  outputs           = ["RequirementView with one laned SVG drawing and matching arrow table per root FR."]
  owns_state        = [state.se_d4_view]
  dependencies      = [module.core_tab_views, module.se_layouts]
  invariants        = ["Every arrow corresponds to a typed schema reference or derived effective need.", "FRs lacking criteria, DPs, or scenarios emit dashed Not in source stub boxes."]
  failure_behavior  = "Return empty RequirementView (triggering a gap card) when the model has no root FRs."
  acceptance_checks = [fr.se_d4_requirement_diagram.criterion.d4_declared_requirement_arrows, scenario.se_d4_d14_graphs]
  cites             = source.systems_plan
}

module "se_d5_decomposition" {
  alias             = "M_D5"
  within            = module.se_builders_subsystem
  realizes          = [dp.se_d5_decomposition_builder]
  inputs            = ["Sibling sets, hierarchy numbers, active/inactive DP sets, scope classifications, and layoutTree."]
  outputs           = ["DecompositionView with mirrored FR/DP zigzag SVG tree and matching nested list."]
  owns_state        = [state.se_d5_view]
  dependencies      = [module.core_tab_views, module.se_layouts]
  invariants        = ["SVG tree and nested list contain identical IDs and hierarchy numbers in identical order.", "Inactive DPs appear dashed with no child FRs."]
  failure_behavior  = "Return empty DecompositionView when no FR hierarchy exists."
  acceptance_checks = [fr.se_d5_decomposition_tree.criterion.d5_mirrored_zigzag_tree, scenario.se_d5_d9_d13_trees]
  cites             = source.systems_plan
}

module "se_d6_rtm" {
  alias             = "M_D6"
  within            = module.se_builders_subsystem
  realizes          = [dp.se_d6_rtm_builder]
  inputs            = ["Active FRs, criteria, effective needs, stakeholders, leaf realizations, scenarios, and CandidateResult evidence."]
  outputs           = ["RTMView containing one traceability row per criterion (plus criterion-less FRs) and full-chain count."]
  owns_state        = [state.se_d6_view]
  dependencies      = [module.core_tab_views]
  invariants        = ["Every active criterion and every criterion-less FR receives a row.", "Unlinked evidence displays No recorded result and never implies a test pass."]
  failure_behavior  = "Return empty RTMView when no active FRs exist."
  acceptance_checks = [fr.se_d6_rtm.criterion.d6_criterion_traceability, scenario.se_d6_d12_tables]
  cites             = source.systems_plan
}

module "se_d7_vcrm" {
  alias             = "M_D7"
  within            = module.se_builders_subsystem
  realizes          = [dp.se_d7_vcrm_builder]
  inputs            = ["Criteria grouped by FR, scenarios with kind and verifies refs, linked evidence, and GridMatrix helpers."]
  outputs           = ["VCRMView containing guarded criterion-by-scenario GridMatrix parts with Count column and Recorded result row."]
  owns_state        = [state.se_d7_view]
  dependencies      = [module.core_tab_views, module.se_grid]
  invariants        = ["Every V mark corresponds to an exact scenario.verifies reference.", "No verification method (test/analysis/inspection) is invented from scenario.kind."]
  failure_behavior  = "Show Missing labels for unverified criteria and No criterion labels for empty scenarios."
  acceptance_checks = [fr.se_d7_vcrm.criterion.d7_exact_verification_marks, scenario.se_d7_d8_d10_d11_matrices]
  cites             = source.systems_plan
}

module "se_d8_allocation" {
  alias             = "M_D8"
  within            = module.se_builders_subsystem
  realizes          = [dp.se_d8_allocation_builder]
  inputs            = ["Active leaf DPs, realizing modules and PVs, declared states, owns_state/reads_state refs, and GridMatrix helpers."]
  outputs           = ["AllocationView holding Realization GridMatrix parts and States (O/R) GridMatrix parts."]
  owns_state        = [state.se_d8_view]
  dependencies      = [module.core_tab_views, module.se_grid]
  invariants        = ["Every R mark matches a declared module.realizes or pv.realizes reference.", "Omitted owns_state renders differently from explicit owns_state = []."]
  failure_behavior  = "Mark unrealized leaf DPs with Not realized and omit empty state tables with a gap card."
  acceptance_checks = [fr.se_d8_allocation_matrix.criterion.d8_exact_realization_and_state_marks, scenario.se_d7_d8_d10_d11_matrices]
  cites             = source.systems_plan
}

module "se_d9_module_structure" {
  alias             = "M_D9"
  within            = module.se_builders_subsystem
  realizes          = [dp.se_d9_module_structure_builder]
  inputs            = ["Declared modules with contains/within links and contract fields, plus layoutTree."]
  outputs           = ["ModuleStructureView with containment SVG tree, contract compartments, and matching nested list."]
  owns_state        = [state.se_d9_view]
  dependencies      = [module.core_tab_views, module.se_layouts]
  invariants        = ["Every composition edge matches an authored contains/within relation.", "No connector lines are inferred from free-text inputs or outputs."]
  failure_behavior  = "Render Not in source inside missing compartments and return empty view when no modules exist."
  acceptance_checks = [fr.se_d9_module_structure.criterion.d9_exact_module_containment, scenario.se_d5_d9_d13_trees]
  cites             = source.systems_plan
}

module "se_d10_n2" {
  alias             = "M_D10"
  within            = module.se_builders_subsystem
  realizes          = [dp.se_d10_n2_builder]
  inputs            = ["Declared modules, module.dependencies lists, and GridMatrix helpers."]
  outputs           = ["N2View holding topologically ordered GridMatrix parts and strongly connected dependency cycles."]
  owns_state        = [state.se_d10_view]
  dependencies      = [module.core_tab_views, module.se_grid]
  invariants        = ["Every D mark matches a declared module.dependencies reference.", "Omitted dependencies render Not declared distinctly from explicit dependencies = [].", "All strongly connected dependency cycles are boxed and listed."]
  failure_behavior  = "Return empty N2View when no modules are declared."
  acceptance_checks = [fr.se_d10_n2_chart.criterion.d10_exact_n2_dependencies, scenario.se_d7_d8_d10_d11_matrices]
  cites             = source.systems_plan
}

module "se_d11_propagation" {
  alias             = "M_D11"
  within            = module.se_builders_subsystem
  realizes          = [dp.se_d11_propagation_builder]
  inputs            = ["Master assessment.Impacts, change scenarios (vary, expect_affected, expect_unaffected), and GridMatrix helpers."]
  outputs           = ["PropagationView holding DP x FR GridMatrix parts and change-scenario comparison rows (agrees/differs/unknown)."]
  owns_state        = [state.se_d11_view]
  dependencies      = [module.core_tab_views, module.se_grid]
  invariants        = ["Every row matches assessment.Impacts identically so D11 and the trace map cannot disagree.", "Unknown cells yield unknown in scenario comparisons rather than agrees."]
  failure_behavior  = "Return empty PropagationView when no master impacts exist."
  acceptance_checks = [fr.se_d11_change_propagation.criterion.d11_consistent_propagation_and_comparison, scenario.se_d7_d8_d10_d11_matrices]
  cites             = source.systems_plan
}

module "se_d12_trade_study" {
  alias             = "M_D12"
  within            = module.se_builders_subsystem
  realizes          = [dp.se_d12_trade_study_builder]
  inputs            = ["Declared decisions, candidates, addressed FRs, and assessed CandidateResult feasibility/Wilson estimates."]
  outputs           = ["TradeView containing one candidate comparison table per decision."]
  owns_state        = [state.se_d12_view]
  dependencies      = [module.core_tab_views]
  invariants        = ["Cells list only DPs present in candidate.dps that control the row's FR.", "No weights, scores, or unassessed probabilities are fabricated; missing evidence displays Insufficient evidence."]
  failure_behavior  = "Return empty TradeView (rendering a gap card) when no decisions are declared."
  acceptance_checks = [fr.se_d12_trade_study.criterion.d12_faithful_trade_tables, scenario.se_d6_d12_tables]
  cites             = source.systems_plan
}

module "se_d13_measures_tree" {
  alias             = "M_D13"
  within            = module.se_builders_subsystem
  realizes          = [dp.se_d13_measures_tree_builder]
  inputs            = ["Declared FR criteria, criterion.allocated_from edges, and layoutTree."]
  outputs           = ["MeasuresView containing the criterion hierarchy SVG tree and matching nested list."]
  owns_state        = [state.se_d13_view]
  dependencies      = [module.core_tab_views, module.se_layouts]
  invariants        = ["Every tree edge matches an exact criterion.allocated_from reference.", "Qualitative criteria without metric/op/value are tagged Not measurable."]
  failure_behavior  = "Return empty MeasuresView when no criteria exist."
  acceptance_checks = [fr.se_d13_measures_tree.criterion.d13_exact_allocation_tree, scenario.se_d5_d9_d13_trees]
  cites             = source.systems_plan
}

module "se_d14_junction" {
  alias             = "M_D14"
  within            = module.se_builders_subsystem
  realizes          = [dp.se_d14_junction_builder]
  inputs            = ["Assessed ScopeResult classifications, pairings, realizing modules, and layoutGraph."]
  outputs           = ["JunctionDiagramView holding S/C/F/? scope composition SVG drawings consistent with the engineering junction table."]
  owns_state        = [state.se_d14_view]
  dependencies      = [module.core_tab_views, module.se_layouts]
  invariants        = ["Junction types derive strictly from ScopeResult.Classification (uncoupled->S, decoupled->C, coupled->F, unresolved->?).", "Unresolved scopes link directly to their matrix on the Architecture tab."]
  failure_behavior  = "Return empty JunctionDiagramView when no assessed scopes exist."
  acceptance_checks = [fr.se_d14_module_junction.criterion.d14_classification_derived_junctions, scenario.se_d4_d14_graphs]
  cites             = source.systems_plan
}

# ---------------------------------------------------------------------------
# Runtime execution flows (three CLI subcommands)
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
  output = "Self-contained accessible HTML diagram on stdout or atomically replaced FILE, or blocked report on stderr."
  steps = [
    module.diagram_cli,
    module.diagram_bridge,
    module.core_tab_views,
    [module.trace_map, module.se_text, module.se_grid, module.se_layouts],
    [
      module.se_d1_dmm,
      module.se_d2_dsm,
      module.se_d3_mdm,
      module.se_d4_requirement,
      module.se_d5_decomposition,
      module.se_d6_rtm,
      module.se_d7_vcrm,
      module.se_d8_allocation,
      module.se_d9_module_structure,
      module.se_d10_n2,
      module.se_d11_propagation,
      module.se_d12_trade_study,
      module.se_d13_measures_tree,
      module.se_d14_junction,
    ],
    module.se_index,
    module.diagram_renderer,
    module.diagram_sink,
  ]
  cites = [source.diagram_plan, source.systems_plan]
}
