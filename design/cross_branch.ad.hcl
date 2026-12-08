# Cross-branch leaf-to-leaf influences resolving the 31 x 31 master matrix
# under workload.semantic_changes.
#
# Sibling-scope cells are declared in design.ad.hcl, validate.ad.hcl,
# diagram.ad.hcl, and systems.ad.hcl. This file declares every cross-branch
# leaf pair (both material causal dependencies and justified zeros) so that
# the master matrix contains no implicit unknowns and every shared-state pair
# has an explicit influence assessment.

# ---------------------------------------------------------------------------
# 1. fr.report_version (Scope A: dp.command_router)
# ---------------------------------------------------------------------------

influence {
  from = [
    dp.file_and_syntax_admission,
    dp.schema_and_graph_resolver,
    dp.snapshot_selector,
    dp.core_assessment_engine,
    dp.local_owner_registry,
    dp.validation_presenter,
    dp.diagram_arg_parser,
    dp.diagram_assessment_bridge,
    dp.embedded_html_renderer,
    dp.buffered_diagram_sink,
    dp.core_views_builder,
    dp.trace_map_builder,
    dp.se_text_catalog,
    dp.se_grid_matrix_primitive,
    dp.se_layout_engines,
    dp.se_tab_index,
    dp.se_d1_dmm_builder,
    dp.se_d2_dsm_builder,
    dp.se_d3_mdm_builder,
    dp.se_d4_requirement_builder,
    dp.se_d5_decomposition_builder,
    dp.se_d6_rtm_builder,
    dp.se_d7_vcrm_builder,
    dp.se_d8_allocation_builder,
    dp.se_d9_module_structure_builder,
    dp.se_d10_n2_builder,
    dp.se_d11_propagation_builder,
    dp.se_d12_trade_study_builder,
    dp.se_d13_measures_tree_builder,
    dp.se_d14_junction_builder,
  ]
  to       = fr.report_version
  effect   = "none"
  because  = "The version handler prints main.buildVersion and exits without invoking any validation, diagram, or systems engineering package."
  under    = workload.semantic_changes
  holds_if = [assumption.fixed_stage_contracts]
  cites    = source.axiomatic_design_doc
}

# ---------------------------------------------------------------------------
# 2-3. Admission leaves (Scope B: dp.input_admission)
# ---------------------------------------------------------------------------

influence {
  from = [
    dp.version_handler,
    dp.snapshot_selector,
    dp.core_assessment_engine,
    dp.local_owner_registry,
    dp.validation_presenter,
    dp.diagram_arg_parser,
    dp.diagram_assessment_bridge,
    dp.embedded_html_renderer,
    dp.buffered_diagram_sink,
    dp.core_views_builder,
    dp.trace_map_builder,
    dp.se_text_catalog,
    dp.se_grid_matrix_primitive,
    dp.se_layout_engines,
    dp.se_tab_index,
    dp.se_d1_dmm_builder,
    dp.se_d2_dsm_builder,
    dp.se_d3_mdm_builder,
    dp.se_d4_requirement_builder,
    dp.se_d5_decomposition_builder,
    dp.se_d6_rtm_builder,
    dp.se_d7_vcrm_builder,
    dp.se_d8_allocation_builder,
    dp.se_d9_module_structure_builder,
    dp.se_d10_n2_builder,
    dp.se_d11_propagation_builder,
    dp.se_d12_trade_study_builder,
    dp.se_d13_measures_tree_builder,
    dp.se_d14_junction_builder,
  ]
  to       = fr.select_and_parse_source
  effect   = "none"
  because  = "File selection and restricted HCL syntax parsing depend only on the input path and pinned expression profile, never on version identity or downstream stages."
  under    = workload.semantic_changes
  holds_if = [assumption.fixed_stage_contracts, assumption.fixed_expression_profile]
  cites    = source.axiomatic_design_doc
}

influence {
  from = [
    dp.version_handler,
    dp.snapshot_selector,
    dp.core_assessment_engine,
    dp.local_owner_registry,
    dp.validation_presenter,
    dp.diagram_arg_parser,
    dp.diagram_assessment_bridge,
    dp.embedded_html_renderer,
    dp.buffered_diagram_sink,
    dp.core_views_builder,
    dp.trace_map_builder,
    dp.se_text_catalog,
    dp.se_grid_matrix_primitive,
    dp.se_layout_engines,
    dp.se_tab_index,
    dp.se_d1_dmm_builder,
    dp.se_d2_dsm_builder,
    dp.se_d3_mdm_builder,
    dp.se_d4_requirement_builder,
    dp.se_d5_decomposition_builder,
    dp.se_d6_rtm_builder,
    dp.se_d7_vcrm_builder,
    dp.se_d8_allocation_builder,
    dp.se_d9_module_structure_builder,
    dp.se_d10_n2_builder,
    dp.se_d11_propagation_builder,
    dp.se_d12_trade_study_builder,
    dp.se_d13_measures_tree_builder,
    dp.se_d14_junction_builder,
  ]
  to       = fr.decode_and_resolve_graph
  effect   = "none"
  because  = "Schema decoding and typed graph resolution operate solely on parsed syntax units under the pinned core/1 schema, independent of tool version and downstream consumers."
  under    = workload.semantic_changes
  holds_if = [assumption.fixed_stage_contracts, assumption.read_only_downstream]
  cites    = source.axiomatic_design_doc
}

# ---------------------------------------------------------------------------
# 4-7. Validation leaves (Scope C: dp.validation_pipeline)
# ---------------------------------------------------------------------------

influence {
  from             = [dp.file_and_syntax_admission, dp.schema_and_graph_resolver]
  to               = fr.select_snapshot
  effect           = "material"
  mechanism        = "Parsed sources and resolved graph entities directly determine the candidates, contexts, workloads, and hierarchy links available for snapshot selection."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.axiomatic_design_doc
}

influence {
  from = [
    dp.version_handler,
    dp.diagram_arg_parser,
    dp.diagram_assessment_bridge,
    dp.embedded_html_renderer,
    dp.buffered_diagram_sink,
    dp.core_views_builder,
    dp.trace_map_builder,
    dp.se_text_catalog,
    dp.se_grid_matrix_primitive,
    dp.se_layout_engines,
    dp.se_tab_index,
    dp.se_d1_dmm_builder,
    dp.se_d2_dsm_builder,
    dp.se_d3_mdm_builder,
    dp.se_d4_requirement_builder,
    dp.se_d5_decomposition_builder,
    dp.se_d6_rtm_builder,
    dp.se_d7_vcrm_builder,
    dp.se_d8_allocation_builder,
    dp.se_d9_module_structure_builder,
    dp.se_d10_n2_builder,
    dp.se_d11_propagation_builder,
    dp.se_d12_trade_study_builder,
    dp.se_d13_measures_tree_builder,
    dp.se_d14_junction_builder,
  ]
  to       = fr.select_snapshot
  effect   = "none"
  because  = "Snapshot selection depends only on the resolved graph and requested candidate/context, never on build version or diagram packages."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.axiomatic_design_doc
}

influence {
  from             = [dp.file_and_syntax_admission, dp.schema_and_graph_resolver]
  to               = fr.assess_core
  effect           = "material"
  mechanism        = "Admitted sources and resolved typed graph records supply the FRs, DPs, influences, criteria, expectations, and evidence evaluated by core assessment."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.axiomatic_design_doc
}

influence {
  from = [
    dp.version_handler,
    dp.diagram_arg_parser,
    dp.diagram_assessment_bridge,
    dp.embedded_html_renderer,
    dp.buffered_diagram_sink,
    dp.core_views_builder,
    dp.trace_map_builder,
    dp.se_text_catalog,
    dp.se_grid_matrix_primitive,
    dp.se_layout_engines,
    dp.se_tab_index,
    dp.se_d1_dmm_builder,
    dp.se_d2_dsm_builder,
    dp.se_d3_mdm_builder,
    dp.se_d4_requirement_builder,
    dp.se_d5_decomposition_builder,
    dp.se_d6_rtm_builder,
    dp.se_d7_vcrm_builder,
    dp.se_d8_allocation_builder,
    dp.se_d9_module_structure_builder,
    dp.se_d10_n2_builder,
    dp.se_d11_propagation_builder,
    dp.se_d12_trade_study_builder,
    dp.se_d13_measures_tree_builder,
    dp.se_d14_junction_builder,
  ]
  to       = fr.assess_core
  effect   = "none"
  because  = "Core assessment operates solely on the selected Snapshot and never reads build version or diagram presentation packages."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.axiomatic_design_doc
}

influence {
  from             = [dp.file_and_syntax_admission, dp.schema_and_graph_resolver]
  to               = fr.assess_attachments
  effect           = "material"
  mechanism        = "Manifest selection, attachment parsing, and envelope/subject resolution directly supply the extensions and attachments checked by built-in owners."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.axiomatic_design_doc
}

influence {
  from = [
    dp.version_handler,
    dp.diagram_arg_parser,
    dp.diagram_assessment_bridge,
    dp.embedded_html_renderer,
    dp.buffered_diagram_sink,
    dp.core_views_builder,
    dp.trace_map_builder,
    dp.se_text_catalog,
    dp.se_grid_matrix_primitive,
    dp.se_layout_engines,
    dp.se_tab_index,
    dp.se_d1_dmm_builder,
    dp.se_d2_dsm_builder,
    dp.se_d3_mdm_builder,
    dp.se_d4_requirement_builder,
    dp.se_d5_decomposition_builder,
    dp.se_d6_rtm_builder,
    dp.se_d7_vcrm_builder,
    dp.se_d8_allocation_builder,
    dp.se_d9_module_structure_builder,
    dp.se_d10_n2_builder,
    dp.se_d11_propagation_builder,
    dp.se_d12_trade_study_builder,
    dp.se_d13_measures_tree_builder,
    dp.se_d14_junction_builder,
  ]
  to       = fr.assess_attachments
  effect   = "none"
  because  = "Owner assessment inspects only the manifest, attachment envelopes, and core snapshot without depending on build version or diagram packages."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.axiomatic_design_doc
}

influence {
  from             = [dp.version_handler]
  to               = fr.deliver_validation_report
  effect           = "material"
  mechanism        = "The validation report header embeds ToolVersion from main.buildVersion."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.axiomatic_design_doc
}

influence {
  from             = [dp.file_and_syntax_admission, dp.schema_and_graph_resolver]
  to               = fr.deliver_validation_report
  effect           = "material"
  mechanism        = "Input, syntax, decoding, and graph resolution findings and source ranges are composed directly into the validation report and exit code."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.axiomatic_design_doc
}

influence {
  from = [
    dp.diagram_arg_parser,
    dp.diagram_assessment_bridge,
    dp.embedded_html_renderer,
    dp.buffered_diagram_sink,
    dp.core_views_builder,
    dp.trace_map_builder,
    dp.se_text_catalog,
    dp.se_grid_matrix_primitive,
    dp.se_layout_engines,
    dp.se_tab_index,
    dp.se_d1_dmm_builder,
    dp.se_d2_dsm_builder,
    dp.se_d3_mdm_builder,
    dp.se_d4_requirement_builder,
    dp.se_d5_decomposition_builder,
    dp.se_d6_rtm_builder,
    dp.se_d7_vcrm_builder,
    dp.se_d8_allocation_builder,
    dp.se_d9_module_structure_builder,
    dp.se_d10_n2_builder,
    dp.se_d11_propagation_builder,
    dp.se_d12_trade_study_builder,
    dp.se_d13_measures_tree_builder,
    dp.se_d14_junction_builder,
  ]
  to       = fr.deliver_validation_report
  effect   = "none"
  because  = "Validation composition and text reporting do not import or depend on any diagram or systems engineering package."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.diagram_plan
}

# ---------------------------------------------------------------------------
# 8-11. Diagram outer leaves (Scope D: dp.diagram_pipeline)
# ---------------------------------------------------------------------------

influence {
  from = [
    dp.version_handler,
    dp.file_and_syntax_admission,
    dp.schema_and_graph_resolver,
    dp.snapshot_selector,
    dp.core_assessment_engine,
    dp.local_owner_registry,
    dp.validation_presenter,
    dp.core_views_builder,
    dp.trace_map_builder,
    dp.se_text_catalog,
    dp.se_grid_matrix_primitive,
    dp.se_layout_engines,
    dp.se_tab_index,
    dp.se_d1_dmm_builder,
    dp.se_d2_dsm_builder,
    dp.se_d3_mdm_builder,
    dp.se_d4_requirement_builder,
    dp.se_d5_decomposition_builder,
    dp.se_d6_rtm_builder,
    dp.se_d7_vcrm_builder,
    dp.se_d8_allocation_builder,
    dp.se_d9_module_structure_builder,
    dp.se_d10_n2_builder,
    dp.se_d11_propagation_builder,
    dp.se_d12_trade_study_builder,
    dp.se_d13_measures_tree_builder,
    dp.se_d14_junction_builder,
  ]
  to       = fr.parse_diagram_request
  effect   = "none"
  because  = "Diagram CLI argument parsing runs before any file access, validation stage, or diagram builder."
  under    = workload.semantic_changes
  holds_if = [assumption.fixed_stage_contracts]
  cites    = source.diagram_plan
}

influence {
  from = [
    dp.version_handler,
    dp.file_and_syntax_admission,
    dp.schema_and_graph_resolver,
    dp.snapshot_selector,
    dp.core_assessment_engine,
    dp.local_owner_registry,
    dp.validation_presenter,
  ]
  to               = fr.bridge_validated_snapshot
  effect           = "material"
  mechanism        = "runDiagram calls validate.Run (exercising admission, selection, assessment, owners, composition, and tool version) and delegates blocked core diagnostics to report.Render."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.diagram_plan
}

influence {
  from = [
    dp.core_views_builder,
    dp.trace_map_builder,
    dp.se_text_catalog,
    dp.se_grid_matrix_primitive,
    dp.se_layout_engines,
    dp.se_tab_index,
    dp.se_d1_dmm_builder,
    dp.se_d2_dsm_builder,
    dp.se_d3_mdm_builder,
    dp.se_d4_requirement_builder,
    dp.se_d5_decomposition_builder,
    dp.se_d6_rtm_builder,
    dp.se_d7_vcrm_builder,
    dp.se_d8_allocation_builder,
    dp.se_d9_module_structure_builder,
    dp.se_d10_n2_builder,
    dp.se_d11_propagation_builder,
    dp.se_d12_trade_study_builder,
    dp.se_d13_measures_tree_builder,
    dp.se_d14_junction_builder,
  ]
  to       = fr.bridge_validated_snapshot
  effect   = "none"
  because  = "View-model and SE diagram builders run strictly after snapshot gating and never alter validate.Run or blocked-assessment diagnostics."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.diagram_plan
}

influence {
  from = [
    dp.core_views_builder,
    dp.trace_map_builder,
    dp.se_text_catalog,
    dp.se_grid_matrix_primitive,
    dp.se_layout_engines,
    dp.se_tab_index,
    dp.se_d1_dmm_builder,
    dp.se_d2_dsm_builder,
    dp.se_d3_mdm_builder,
    dp.se_d4_requirement_builder,
    dp.se_d5_decomposition_builder,
    dp.se_d6_rtm_builder,
    dp.se_d7_vcrm_builder,
    dp.se_d8_allocation_builder,
    dp.se_d9_module_structure_builder,
    dp.se_d10_n2_builder,
    dp.se_d11_propagation_builder,
    dp.se_d12_trade_study_builder,
    dp.se_d13_measures_tree_builder,
    dp.se_d14_junction_builder,
  ]
  to               = fr.render_diagram_html
  effect           = "material"
  mechanism        = "The embedded HTML templates directly read the Page structs, trace map SVG, fixed SE text, GridMatrix tables, tree/graph SVGs, SE index cards, and all fourteen SE view structs."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = [source.diagram_plan, source.systems_plan]
}

influence {
  from = [
    dp.version_handler,
    dp.file_and_syntax_admission,
    dp.schema_and_graph_resolver,
    dp.snapshot_selector,
    dp.core_assessment_engine,
    dp.local_owner_registry,
    dp.validation_presenter,
  ]
  to       = fr.render_diagram_html
  effect   = "none"
  because  = "diagram.Render accepts only a plain diagram.Page value and io.Writer, with no direct dependency on version injection or validation pipeline internals."
  under    = workload.semantic_changes
  holds_if = [assumption.fixed_stage_contracts]
  cites    = source.diagram_plan
}

influence {
  from = [
    dp.version_handler,
    dp.file_and_syntax_admission,
    dp.schema_and_graph_resolver,
    dp.snapshot_selector,
    dp.core_assessment_engine,
    dp.local_owner_registry,
    dp.validation_presenter,
    dp.core_views_builder,
    dp.trace_map_builder,
    dp.se_text_catalog,
    dp.se_grid_matrix_primitive,
    dp.se_layout_engines,
    dp.se_tab_index,
    dp.se_d1_dmm_builder,
    dp.se_d2_dsm_builder,
    dp.se_d3_mdm_builder,
    dp.se_d4_requirement_builder,
    dp.se_d5_decomposition_builder,
    dp.se_d6_rtm_builder,
    dp.se_d7_vcrm_builder,
    dp.se_d8_allocation_builder,
    dp.se_d9_module_structure_builder,
    dp.se_d10_n2_builder,
    dp.se_d11_propagation_builder,
    dp.se_d12_trade_study_builder,
    dp.se_d13_measures_tree_builder,
    dp.se_d14_junction_builder,
  ]
  to       = fr.deliver_diagram_bytes
  effect   = "none"
  because  = "deliverDiagram treats the rendered HTML buffer as opaque bytes and depends only on the output path from diagram_arg_parser."
  under    = workload.semantic_changes
  holds_if = [assumption.fixed_stage_contracts]
  cites    = source.diagram_plan
}

# ---------------------------------------------------------------------------
# 12-13. Core view builder & trace map leaves (Scope E: dp.diagram_view_builder)
# ---------------------------------------------------------------------------

influence {
  from = [
    dp.version_handler,
    dp.file_and_syntax_admission,
    dp.schema_and_graph_resolver,
    dp.snapshot_selector,
    dp.core_assessment_engine,
    dp.local_owner_registry,
    dp.diagram_assessment_bridge,
  ]
  to               = fr.build_core_tab_views
  effect           = "material"
  mechanism        = "newBuilder and core tab mappers read ToolVersion, source file paths, resolved graph records, Snapshot, Scopes, Candidates, Impacts, Owners, and Findings from the bridged validate.Result."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = [source.diagram_plan, source.systems_plan]
}

influence {
  from = [
    dp.validation_presenter,
    dp.diagram_arg_parser,
    dp.embedded_html_renderer,
    dp.buffered_diagram_sink,
    dp.se_text_catalog,
    dp.se_grid_matrix_primitive,
    dp.se_layout_engines,
    dp.se_tab_index,
    dp.se_d1_dmm_builder,
    dp.se_d2_dsm_builder,
    dp.se_d3_mdm_builder,
    dp.se_d4_requirement_builder,
    dp.se_d5_decomposition_builder,
    dp.se_d6_rtm_builder,
    dp.se_d7_vcrm_builder,
    dp.se_d8_allocation_builder,
    dp.se_d9_module_structure_builder,
    dp.se_d10_n2_builder,
    dp.se_d11_propagation_builder,
    dp.se_d12_trade_study_builder,
    dp.se_d13_measures_tree_builder,
    dp.se_d14_junction_builder,
  ]
  to       = fr.build_core_tab_views
  effect   = "none"
  because  = "Core tab mappers do not read text report formatting, CLI output paths, HTML templates, byte delivery, or downstream SE diagram views."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = [source.diagram_plan, source.systems_plan]
}

influence {
  from = [
    dp.file_and_syntax_admission,
    dp.schema_and_graph_resolver,
    dp.snapshot_selector,
    dp.core_assessment_engine,
    dp.diagram_assessment_bridge,
  ]
  to               = fr.build_trace_map
  effect           = "material"
  mechanism        = "buildTraceMap derives five-column SVG nodes and selected-DP influence curves from active leaf entities, effective needs, and master impact sets in the bridged Result."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = [source.diagram_plan, source.systems_plan]
}

influence {
  from = [
    dp.version_handler,
    dp.local_owner_registry,
    dp.validation_presenter,
    dp.diagram_arg_parser,
    dp.embedded_html_renderer,
    dp.buffered_diagram_sink,
    dp.se_text_catalog,
    dp.se_grid_matrix_primitive,
    dp.se_layout_engines,
    dp.se_tab_index,
    dp.se_d1_dmm_builder,
    dp.se_d2_dsm_builder,
    dp.se_d3_mdm_builder,
    dp.se_d4_requirement_builder,
    dp.se_d5_decomposition_builder,
    dp.se_d6_rtm_builder,
    dp.se_d7_vcrm_builder,
    dp.se_d8_allocation_builder,
    dp.se_d9_module_structure_builder,
    dp.se_d10_n2_builder,
    dp.se_d11_propagation_builder,
    dp.se_d12_trade_study_builder,
    dp.se_d13_measures_tree_builder,
    dp.se_d14_junction_builder,
  ]
  to       = fr.build_trace_map
  effect   = "none"
  because  = "The trace map layout reads only active core model links and master impact sets, independent of tool version, attachment owners, text/HTML rendering, and SE diagrams."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = [source.diagram_plan, source.systems_plan]
}

# ---------------------------------------------------------------------------
# 14-17. SE primitives & tab index leaves (Scope F: dp.systems_diagrams_subsystem)
# ---------------------------------------------------------------------------

influence {
  from = [
    dp.version_handler,
    dp.file_and_syntax_admission,
    dp.schema_and_graph_resolver,
    dp.snapshot_selector,
    dp.core_assessment_engine,
    dp.local_owner_registry,
    dp.validation_presenter,
    dp.diagram_arg_parser,
    dp.diagram_assessment_bridge,
    dp.embedded_html_renderer,
    dp.buffered_diagram_sink,
    dp.core_views_builder,
    dp.trace_map_builder,
    dp.se_d1_dmm_builder,
    dp.se_d2_dsm_builder,
    dp.se_d3_mdm_builder,
    dp.se_d4_requirement_builder,
    dp.se_d5_decomposition_builder,
    dp.se_d6_rtm_builder,
    dp.se_d7_vcrm_builder,
    dp.se_d8_allocation_builder,
    dp.se_d9_module_structure_builder,
    dp.se_d10_n2_builder,
    dp.se_d11_propagation_builder,
    dp.se_d12_trade_study_builder,
    dp.se_d13_measures_tree_builder,
    dp.se_d14_junction_builder,
  ]
  to       = fr.se_diagram_explanations
  effect   = "none"
  because  = "systems_text.go is a static, model-independent catalog of plain-English diagram descriptions and glossary terms."
  under    = workload.semantic_changes
  holds_if = [assumption.fixed_stage_contracts]
  cites    = source.systems_plan
}

influence {
  from = [
    dp.version_handler,
    dp.file_and_syntax_admission,
    dp.schema_and_graph_resolver,
    dp.snapshot_selector,
    dp.core_assessment_engine,
    dp.local_owner_registry,
    dp.validation_presenter,
    dp.diagram_arg_parser,
    dp.diagram_assessment_bridge,
    dp.embedded_html_renderer,
    dp.buffered_diagram_sink,
    dp.core_views_builder,
    dp.trace_map_builder,
    dp.se_d1_dmm_builder,
    dp.se_d2_dsm_builder,
    dp.se_d3_mdm_builder,
    dp.se_d4_requirement_builder,
    dp.se_d5_decomposition_builder,
    dp.se_d6_rtm_builder,
    dp.se_d7_vcrm_builder,
    dp.se_d8_allocation_builder,
    dp.se_d9_module_structure_builder,
    dp.se_d10_n2_builder,
    dp.se_d11_propagation_builder,
    dp.se_d12_trade_study_builder,
    dp.se_d13_measures_tree_builder,
    dp.se_d14_junction_builder,
  ]
  to       = fr.se_accessible_matrix_grid
  effect   = "none"
  because  = "GridMatrix and guardGrid are domain-independent matrix container and branch-splitting primitives."
  under    = workload.semantic_changes
  holds_if = [assumption.fixed_stage_contracts]
  cites    = source.systems_plan
}

influence {
  from = [
    dp.version_handler,
    dp.file_and_syntax_admission,
    dp.schema_and_graph_resolver,
    dp.snapshot_selector,
    dp.core_assessment_engine,
    dp.local_owner_registry,
    dp.validation_presenter,
    dp.diagram_arg_parser,
    dp.diagram_assessment_bridge,
    dp.embedded_html_renderer,
    dp.buffered_diagram_sink,
    dp.core_views_builder,
    dp.trace_map_builder,
    dp.se_d1_dmm_builder,
    dp.se_d2_dsm_builder,
    dp.se_d3_mdm_builder,
    dp.se_d4_requirement_builder,
    dp.se_d5_decomposition_builder,
    dp.se_d6_rtm_builder,
    dp.se_d7_vcrm_builder,
    dp.se_d8_allocation_builder,
    dp.se_d9_module_structure_builder,
    dp.se_d10_n2_builder,
    dp.se_d11_propagation_builder,
    dp.se_d12_trade_study_builder,
    dp.se_d13_measures_tree_builder,
    dp.se_d14_junction_builder,
  ]
  to       = fr.se_geometric_layouts
  effect   = "none"
  because  = "layoutTree and layoutGraph are pure model-free geometric layout engines."
  under    = workload.semantic_changes
  holds_if = [assumption.fixed_stage_contracts]
  cites    = source.systems_plan
}

influence {
  from = [
    dp.core_views_builder,
    dp.se_d1_dmm_builder,
    dp.se_d2_dsm_builder,
    dp.se_d3_mdm_builder,
    dp.se_d4_requirement_builder,
    dp.se_d5_decomposition_builder,
    dp.se_d6_rtm_builder,
    dp.se_d7_vcrm_builder,
    dp.se_d8_allocation_builder,
    dp.se_d9_module_structure_builder,
    dp.se_d10_n2_builder,
    dp.se_d11_propagation_builder,
    dp.se_d12_trade_study_builder,
    dp.se_d13_measures_tree_builder,
    dp.se_d14_junction_builder,
  ]
  to               = fr.se_diagram_index
  effect           = "material"
  mechanism        = "b.systems(page) reads tabDefinitions from core_views_builder, queries HasData() on every D1-D14 view, and aggregates usedSymbols across the grid builders."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.systems_plan
}

influence {
  from = [
    dp.version_handler,
    dp.file_and_syntax_admission,
    dp.schema_and_graph_resolver,
    dp.snapshot_selector,
    dp.core_assessment_engine,
    dp.local_owner_registry,
    dp.validation_presenter,
    dp.diagram_arg_parser,
    dp.diagram_assessment_bridge,
    dp.embedded_html_renderer,
    dp.buffered_diagram_sink,
    dp.trace_map_builder,
  ]
  to       = fr.se_diagram_index
  effect   = "none"
  because  = "The Systems tab index reads only DiagramInfo, tabDefinitions, and the finished D1-D14 view structs without reading validation internals, trace map geometry, templates, or output delivery."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.systems_plan
}

# ---------------------------------------------------------------------------
# 18-31. Fourteen SE Diagram Builder leaves (Scope G: dp.se_diagram_builders)
# ---------------------------------------------------------------------------

# --- D1: Domain Mapping Matrix (uses core_views_builder master matrix; no GridMatrix, no layoutTree/Graph) ---
influence {
  from = [
    dp.file_and_syntax_admission,
    dp.schema_and_graph_resolver,
    dp.snapshot_selector,
    dp.core_assessment_engine,
    dp.diagram_assessment_bridge,
    dp.core_views_builder,
  ]
  to               = fr.se_d1_dmm
  effect           = "material"
  mechanism        = "D1 wraps the master FR x DP matrix produced from the assessed snapshot and core_views_builder matrices."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.systems_plan
}

influence {
  from = [
    dp.version_handler,
    dp.local_owner_registry,
    dp.validation_presenter,
    dp.diagram_arg_parser,
    dp.embedded_html_renderer,
    dp.buffered_diagram_sink,
    dp.trace_map_builder,
    dp.se_text_catalog,
    dp.se_grid_matrix_primitive,
    dp.se_layout_engines,
    dp.se_tab_index,
  ]
  to       = fr.se_d1_dmm
  effect   = "none"
  because  = "D1 reuses the architecture tab's Matrix directly and does not depend on version, owners, trace map, SE prose, GridMatrix, layout engines, tab index, or rendering/delivery."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.systems_plan
}

# --- D2: Design Structure Matrix (uses GridMatrix; no layoutTree/Graph) ---
influence {
  from = [
    dp.file_and_syntax_admission,
    dp.schema_and_graph_resolver,
    dp.snapshot_selector,
    dp.core_assessment_engine,
    dp.diagram_assessment_bridge,
    dp.core_views_builder,
    dp.se_grid_matrix_primitive,
  ]
  to               = fr.se_d2_dsm
  effect           = "material"
  mechanism        = "b.dsm() reads the assessed master scope pairing, order, cells, and cycles through builder indexes and emits guarded GridMatrix parts."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.systems_plan
}

influence {
  from = [
    dp.version_handler,
    dp.local_owner_registry,
    dp.validation_presenter,
    dp.diagram_arg_parser,
    dp.embedded_html_renderer,
    dp.buffered_diagram_sink,
    dp.trace_map_builder,
    dp.se_text_catalog,
    dp.se_layout_engines,
    dp.se_tab_index,
  ]
  to       = fr.se_d2_dsm
  effect   = "none"
  because  = "D2 depends only on assessed master scope data, builder indexes, and GridMatrix primitives."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.systems_plan
}

# --- D3: Multi-Domain Matrix (uses GridMatrix; no layoutTree/Graph) ---
influence {
  from = [
    dp.file_and_syntax_admission,
    dp.schema_and_graph_resolver,
    dp.snapshot_selector,
    dp.core_assessment_engine,
    dp.diagram_assessment_bridge,
    dp.core_views_builder,
    dp.se_grid_matrix_primitive,
  ]
  to               = fr.se_d3_mdm
  effect           = "material"
  mechanism        = "b.mdm() reads declared cross-domain references and master scope cells through builder indexes and emits summary and detail GridMatrix blocks."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.systems_plan
}

influence {
  from = [
    dp.version_handler,
    dp.local_owner_registry,
    dp.validation_presenter,
    dp.diagram_arg_parser,
    dp.embedded_html_renderer,
    dp.buffered_diagram_sink,
    dp.trace_map_builder,
    dp.se_text_catalog,
    dp.se_layout_engines,
    dp.se_tab_index,
  ]
  to       = fr.se_d3_mdm
  effect   = "none"
  because  = "D3 depends only on core graph links, assessed master cells, builder indexes, and GridMatrix primitives."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.systems_plan
}

# --- D4: Requirement Diagram (uses layoutGraph; no GridMatrix) ---
influence {
  from = [
    dp.file_and_syntax_admission,
    dp.schema_and_graph_resolver,
    dp.snapshot_selector,
    dp.core_assessment_engine,
    dp.diagram_assessment_bridge,
    dp.core_views_builder,
    dp.se_layout_engines,
  ]
  to               = fr.se_d4_requirement_diagram
  effect           = "material"
  mechanism        = "b.requirementDiagrams() reads typed requirement links and effective needs from builder indexes and lays out each per-root graph via layoutGraph."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.systems_plan
}

influence {
  from = [
    dp.version_handler,
    dp.local_owner_registry,
    dp.validation_presenter,
    dp.diagram_arg_parser,
    dp.embedded_html_renderer,
    dp.buffered_diagram_sink,
    dp.trace_map_builder,
    dp.se_text_catalog,
    dp.se_grid_matrix_primitive,
    dp.se_tab_index,
  ]
  to       = fr.se_d4_requirement_diagram
  effect   = "none"
  because  = "D4 depends only on typed model links, effective needs, builder indexes, and layoutGraph."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.systems_plan
}

# --- D5: Functional Decomposition Tree (uses layoutTree; no GridMatrix) ---
influence {
  from = [
    dp.file_and_syntax_admission,
    dp.schema_and_graph_resolver,
    dp.snapshot_selector,
    dp.core_assessment_engine,
    dp.diagram_assessment_bridge,
    dp.core_views_builder,
    dp.se_layout_engines,
  ]
  to               = fr.se_d5_decomposition_tree
  effect           = "material"
  mechanism        = "b.decomposition() reads FR/DP sibling sets, hierarchy numbers, and scope classifications from builder indexes and positions nodes via layoutTree."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.systems_plan
}

influence {
  from = [
    dp.version_handler,
    dp.local_owner_registry,
    dp.validation_presenter,
    dp.diagram_arg_parser,
    dp.embedded_html_renderer,
    dp.buffered_diagram_sink,
    dp.trace_map_builder,
    dp.se_text_catalog,
    dp.se_grid_matrix_primitive,
    dp.se_tab_index,
  ]
  to       = fr.se_d5_decomposition_tree
  effect   = "none"
  because  = "D5 depends only on hierarchy records, scope classifications, builder indexes, and layoutTree."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.systems_plan
}

# --- D6: Requirements Traceability Matrix (table builder; no GridMatrix, no layoutTree/Graph) ---
influence {
  from = [
    dp.file_and_syntax_admission,
    dp.schema_and_graph_resolver,
    dp.snapshot_selector,
    dp.core_assessment_engine,
    dp.diagram_assessment_bridge,
    dp.core_views_builder,
  ]
  to               = fr.se_d6_rtm
  effect           = "material"
  mechanism        = "b.rtm() reads criteria, effective needs, leaf realizations, scenarios, and candidate evidence results through builder indexes."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.systems_plan
}

influence {
  from = [
    dp.version_handler,
    dp.local_owner_registry,
    dp.validation_presenter,
    dp.diagram_arg_parser,
    dp.embedded_html_renderer,
    dp.buffered_diagram_sink,
    dp.trace_map_builder,
    dp.se_text_catalog,
    dp.se_grid_matrix_primitive,
    dp.se_layout_engines,
    dp.se_tab_index,
  ]
  to       = fr.se_d6_rtm
  effect   = "none"
  because  = "D6 emits plain RTM table rows directly from builder indexes and assessment results without using GridMatrix or SVG layout engines."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.systems_plan
}

# --- D7: Verification Cross-Reference Matrix (uses GridMatrix; no layoutTree/Graph) ---
influence {
  from = [
    dp.file_and_syntax_admission,
    dp.schema_and_graph_resolver,
    dp.snapshot_selector,
    dp.core_assessment_engine,
    dp.diagram_assessment_bridge,
    dp.core_views_builder,
    dp.se_grid_matrix_primitive,
  ]
  to               = fr.se_d7_vcrm
  effect           = "material"
  mechanism        = "b.vcrm() maps criteria against scenarios and linked evidence via builder indexes into guarded GridMatrix tables."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.systems_plan
}

influence {
  from = [
    dp.version_handler,
    dp.local_owner_registry,
    dp.validation_presenter,
    dp.diagram_arg_parser,
    dp.embedded_html_renderer,
    dp.buffered_diagram_sink,
    dp.trace_map_builder,
    dp.se_text_catalog,
    dp.se_layout_engines,
    dp.se_tab_index,
  ]
  to       = fr.se_d7_vcrm
  effect   = "none"
  because  = "D7 depends only on criteria, scenarios, evidence links, builder indexes, and GridMatrix primitives."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.systems_plan
}

# --- D8: Allocation Matrix (uses GridMatrix; no layoutTree/Graph) ---
influence {
  from = [
    dp.file_and_syntax_admission,
    dp.schema_and_graph_resolver,
    dp.snapshot_selector,
    dp.core_assessment_engine,
    dp.diagram_assessment_bridge,
    dp.core_views_builder,
    dp.se_grid_matrix_primitive,
  ]
  to               = fr.se_d8_allocation_matrix
  effect           = "material"
  mechanism        = "b.allocation() maps active leaf DPs to realizing modules/PVs and maps states to owners/readers via builder indexes into GridMatrix tables."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.systems_plan
}

influence {
  from = [
    dp.version_handler,
    dp.local_owner_registry,
    dp.validation_presenter,
    dp.diagram_arg_parser,
    dp.embedded_html_renderer,
    dp.buffered_diagram_sink,
    dp.trace_map_builder,
    dp.se_text_catalog,
    dp.se_layout_engines,
    dp.se_tab_index,
  ]
  to       = fr.se_d8_allocation_matrix
  effect   = "none"
  because  = "D8 depends only on active leaf DPs, module/PV realizations, state declarations, builder indexes, and GridMatrix primitives."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.systems_plan
}

# --- D9: Module Structure Diagram (uses layoutTree; no GridMatrix) ---
influence {
  from = [
    dp.file_and_syntax_admission,
    dp.schema_and_graph_resolver,
    dp.snapshot_selector,
    dp.core_assessment_engine,
    dp.diagram_assessment_bridge,
    dp.core_views_builder,
    dp.se_layout_engines,
  ]
  to               = fr.se_d9_module_structure
  effect           = "material"
  mechanism        = "b.moduleStructure() reads module containment and contract compartments from builder indexes and positions the tree via layoutTree."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.systems_plan
}

influence {
  from = [
    dp.version_handler,
    dp.local_owner_registry,
    dp.validation_presenter,
    dp.diagram_arg_parser,
    dp.embedded_html_renderer,
    dp.buffered_diagram_sink,
    dp.trace_map_builder,
    dp.se_text_catalog,
    dp.se_grid_matrix_primitive,
    dp.se_tab_index,
  ]
  to       = fr.se_d9_module_structure
  effect   = "none"
  because  = "D9 depends only on declared module containment and contracts, builder indexes, and layoutTree."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.systems_plan
}

# --- D10: Module Dependency N2 Chart (uses GridMatrix; no layoutTree/Graph) ---
influence {
  from = [
    dp.file_and_syntax_admission,
    dp.schema_and_graph_resolver,
    dp.snapshot_selector,
    dp.core_assessment_engine,
    dp.diagram_assessment_bridge,
    dp.core_views_builder,
    dp.se_grid_matrix_primitive,
  ]
  to               = fr.se_d10_n2_chart
  effect           = "material"
  mechanism        = "b.n2() reads module.dependencies declarations through builder indexes, computes strongly connected cycles, and emits guarded GridMatrix tables."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.systems_plan
}

influence {
  from = [
    dp.version_handler,
    dp.local_owner_registry,
    dp.validation_presenter,
    dp.diagram_arg_parser,
    dp.embedded_html_renderer,
    dp.buffered_diagram_sink,
    dp.trace_map_builder,
    dp.se_text_catalog,
    dp.se_layout_engines,
    dp.se_tab_index,
  ]
  to       = fr.se_d10_n2_chart
  effect   = "none"
  because  = "D10 depends only on module dependency declarations, builder indexes, and GridMatrix primitives."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.systems_plan
}

# --- D11: Change Impact and Propagation Matrix (uses GridMatrix; no layoutTree/Graph) ---
influence {
  from = [
    dp.file_and_syntax_admission,
    dp.schema_and_graph_resolver,
    dp.snapshot_selector,
    dp.core_assessment_engine,
    dp.diagram_assessment_bridge,
    dp.core_views_builder,
    dp.se_grid_matrix_primitive,
  ]
  to               = fr.se_d11_change_propagation
  effect           = "material"
  mechanism        = "b.propagation() reads assessment.Impacts and change scenarios via builder indexes and emits guarded GridMatrix propagation grids and comparison rows."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.systems_plan
}

influence {
  from = [
    dp.version_handler,
    dp.local_owner_registry,
    dp.validation_presenter,
    dp.diagram_arg_parser,
    dp.embedded_html_renderer,
    dp.buffered_diagram_sink,
    dp.trace_map_builder,
    dp.se_text_catalog,
    dp.se_layout_engines,
    dp.se_tab_index,
  ]
  to       = fr.se_d11_change_propagation
  effect   = "none"
  because  = "D11 depends only on master impact sets, change scenarios, builder indexes, and GridMatrix primitives."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.systems_plan
}

# --- D12: Trade Study Table (table builder; no GridMatrix, no layoutTree/Graph) ---
influence {
  from = [
    dp.file_and_syntax_admission,
    dp.schema_and_graph_resolver,
    dp.snapshot_selector,
    dp.core_assessment_engine,
    dp.diagram_assessment_bridge,
    dp.core_views_builder,
  ]
  to               = fr.se_d12_trade_study
  effect           = "material"
  mechanism        = "b.trades() reads decisions, candidates, addressed FRs, and assessed candidate feasibility/Wilson bounds through builder indexes."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.systems_plan
}

influence {
  from = [
    dp.version_handler,
    dp.local_owner_registry,
    dp.validation_presenter,
    dp.diagram_arg_parser,
    dp.embedded_html_renderer,
    dp.buffered_diagram_sink,
    dp.trace_map_builder,
    dp.se_text_catalog,
    dp.se_grid_matrix_primitive,
    dp.se_layout_engines,
    dp.se_tab_index,
  ]
  to       = fr.se_d12_trade_study
  effect   = "none"
  because  = "D12 builds plain trade study table structs directly from decisions and assessment.CandidateResult without GridMatrix or SVG layouts."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.systems_plan
}

# --- D13: Measures Tree (uses layoutTree; no GridMatrix) ---
influence {
  from = [
    dp.file_and_syntax_admission,
    dp.schema_and_graph_resolver,
    dp.snapshot_selector,
    dp.core_assessment_engine,
    dp.diagram_assessment_bridge,
    dp.core_views_builder,
    dp.se_layout_engines,
  ]
  to               = fr.se_d13_measures_tree
  effect           = "material"
  mechanism        = "b.measures() reads criteria and criterion.allocated_from edges through builder indexes and positions nodes via layoutTree."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.systems_plan
}

influence {
  from = [
    dp.version_handler,
    dp.local_owner_registry,
    dp.validation_presenter,
    dp.diagram_arg_parser,
    dp.embedded_html_renderer,
    dp.buffered_diagram_sink,
    dp.trace_map_builder,
    dp.se_text_catalog,
    dp.se_grid_matrix_primitive,
    dp.se_tab_index,
  ]
  to       = fr.se_d13_measures_tree
  effect   = "none"
  because  = "D13 depends only on criteria, allocated_from references, builder indexes, and layoutTree."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.systems_plan
}

# --- D14: Module Junction Diagram (uses layoutGraph; no GridMatrix) ---
influence {
  from = [
    dp.file_and_syntax_admission,
    dp.schema_and_graph_resolver,
    dp.snapshot_selector,
    dp.core_assessment_engine,
    dp.diagram_assessment_bridge,
    dp.core_views_builder,
    dp.se_layout_engines,
  ]
  to               = fr.se_d14_module_junction
  effect           = "material"
  mechanism        = "b.junctionDiagram() reads assessed scope classifications and pairings through builder indexes and routes S/C/F/? drawings via layoutGraph."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.systems_plan
}

influence {
  from = [
    dp.version_handler,
    dp.local_owner_registry,
    dp.validation_presenter,
    dp.diagram_arg_parser,
    dp.embedded_html_renderer,
    dp.buffered_diagram_sink,
    dp.trace_map_builder,
    dp.se_text_catalog,
    dp.se_grid_matrix_primitive,
    dp.se_tab_index,
  ]
  to       = fr.se_d14_module_junction
  effect   = "none"
  because  = "D14 depends only on assessed scope classifications, module realizations, builder indexes, and layoutGraph."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.systems_plan
}
