# Cross-branch leaf-to-leaf influences resolving the 28 x 28 master matrix
# under workload.semantic_changes.
#
# Sibling-scope cells are declared in design.ad.hcl, validate.ad.hcl,
# diagram.ad.hcl, and systems.ad.hcl. This file declares every cross-branch
# leaf pair (both material causal dependencies and justified zeros) so that
# the master matrix contains no implicit unknowns and every shared-state pair
# has an explicit influence assessment. Leaf pairs that share a sibling set
# (for example the four payload builders) are declared with that set.
#
# The workbench reads only the embedded payload, so no validation or
# diagram-pipeline DP acts directly on a client-side leaf: its effect arrives
# through the payload records, snapshots, and navigation presets.

# ---------------------------------------------------------------------------
# 1. fr.report_version (Scope A: dp.command_router)
# ---------------------------------------------------------------------------

influence {
  from     = [dp.file_and_syntax_admission, dp.schema_and_graph_resolver, dp.snapshot_selector, dp.core_assessment_engine, dp.local_owner_registry, dp.validation_presenter, dp.diagram_arg_parser, dp.diagram_assessment_bridge, dp.buffered_diagram_sink, dp.model_records_projector, dp.context_snapshot_builder, dp.navigation_guide_builder, dp.payload_embedder, dp.workbench_shell, dp.workbench_views, dp.se_text_catalog, dp.se_layout_engines, dp.se_canvas_controller, dp.se_d4_requirement_builder, dp.se_d5_decomposition_builder, dp.se_d6_rtm_builder, dp.se_d9_module_structure_builder, dp.se_d13_measures_tree_builder, dp.se_d14_junction_builder, dp.source_text_projector, dp.source_panel, dp.color_theme_switcher]
  to       = fr.report_version
  effect   = "none"
  because  = "The version handler prints main.buildVersion and exits without invoking any validation, diagram, payload, or workbench package."
  under    = workload.semantic_changes
  holds_if = [assumption.fixed_stage_contracts]
  cites    = source.axiomatic_design_doc
}

# ---------------------------------------------------------------------------
# 2-3. Admission leaves (Scope B: dp.input_admission)
# ---------------------------------------------------------------------------

influence {
  from     = [dp.version_handler, dp.snapshot_selector, dp.core_assessment_engine, dp.local_owner_registry, dp.validation_presenter, dp.diagram_arg_parser, dp.diagram_assessment_bridge, dp.buffered_diagram_sink, dp.model_records_projector, dp.context_snapshot_builder, dp.navigation_guide_builder, dp.payload_embedder, dp.workbench_shell, dp.workbench_views, dp.se_text_catalog, dp.se_layout_engines, dp.se_canvas_controller, dp.se_d4_requirement_builder, dp.se_d5_decomposition_builder, dp.se_d6_rtm_builder, dp.se_d9_module_structure_builder, dp.se_d13_measures_tree_builder, dp.se_d14_junction_builder, dp.source_text_projector, dp.source_panel, dp.color_theme_switcher]
  to       = fr.select_and_parse_source
  effect   = "none"
  because  = "File selection and restricted HCL syntax parsing depend only on the input path and pinned expression profile, never on version identity or downstream stages."
  under    = workload.semantic_changes
  holds_if = [assumption.fixed_stage_contracts, assumption.fixed_expression_profile]
  cites    = source.axiomatic_design_doc
}

influence {
  from     = [dp.version_handler, dp.snapshot_selector, dp.core_assessment_engine, dp.local_owner_registry, dp.validation_presenter, dp.diagram_arg_parser, dp.diagram_assessment_bridge, dp.buffered_diagram_sink, dp.model_records_projector, dp.context_snapshot_builder, dp.navigation_guide_builder, dp.payload_embedder, dp.workbench_shell, dp.workbench_views, dp.se_text_catalog, dp.se_layout_engines, dp.se_canvas_controller, dp.se_d4_requirement_builder, dp.se_d5_decomposition_builder, dp.se_d6_rtm_builder, dp.se_d9_module_structure_builder, dp.se_d13_measures_tree_builder, dp.se_d14_junction_builder, dp.source_text_projector, dp.source_panel, dp.color_theme_switcher]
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
  from     = [dp.version_handler, dp.diagram_arg_parser, dp.diagram_assessment_bridge, dp.buffered_diagram_sink, dp.model_records_projector, dp.context_snapshot_builder, dp.navigation_guide_builder, dp.payload_embedder, dp.workbench_shell, dp.workbench_views, dp.se_text_catalog, dp.se_layout_engines, dp.se_canvas_controller, dp.se_d4_requirement_builder, dp.se_d5_decomposition_builder, dp.se_d6_rtm_builder, dp.se_d9_module_structure_builder, dp.se_d13_measures_tree_builder, dp.se_d14_junction_builder, dp.source_text_projector, dp.source_panel, dp.color_theme_switcher]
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
  from     = [dp.version_handler, dp.diagram_arg_parser, dp.diagram_assessment_bridge, dp.buffered_diagram_sink, dp.model_records_projector, dp.context_snapshot_builder, dp.navigation_guide_builder, dp.payload_embedder, dp.workbench_shell, dp.workbench_views, dp.se_text_catalog, dp.se_layout_engines, dp.se_canvas_controller, dp.se_d4_requirement_builder, dp.se_d5_decomposition_builder, dp.se_d6_rtm_builder, dp.se_d9_module_structure_builder, dp.se_d13_measures_tree_builder, dp.se_d14_junction_builder, dp.source_text_projector, dp.source_panel, dp.color_theme_switcher]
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
  from     = [dp.version_handler, dp.diagram_arg_parser, dp.diagram_assessment_bridge, dp.buffered_diagram_sink, dp.model_records_projector, dp.context_snapshot_builder, dp.navigation_guide_builder, dp.payload_embedder, dp.workbench_shell, dp.workbench_views, dp.se_text_catalog, dp.se_layout_engines, dp.se_canvas_controller, dp.se_d4_requirement_builder, dp.se_d5_decomposition_builder, dp.se_d6_rtm_builder, dp.se_d9_module_structure_builder, dp.se_d13_measures_tree_builder, dp.se_d14_junction_builder, dp.source_text_projector, dp.source_panel, dp.color_theme_switcher]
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
  from     = [dp.diagram_arg_parser, dp.diagram_assessment_bridge, dp.buffered_diagram_sink, dp.model_records_projector, dp.context_snapshot_builder, dp.navigation_guide_builder, dp.payload_embedder, dp.workbench_shell, dp.workbench_views, dp.se_text_catalog, dp.se_layout_engines, dp.se_canvas_controller, dp.se_d4_requirement_builder, dp.se_d5_decomposition_builder, dp.se_d6_rtm_builder, dp.se_d9_module_structure_builder, dp.se_d13_measures_tree_builder, dp.se_d14_junction_builder, dp.source_text_projector, dp.source_panel, dp.color_theme_switcher]
  to       = fr.deliver_validation_report
  effect   = "none"
  because  = "Validation composition and text reporting do not import or depend on any diagram, payload, or workbench package."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.diagram_plan
}

# ---------------------------------------------------------------------------
# 8-10. Diagram outer leaves (Scope D: dp.diagram_pipeline)
# ---------------------------------------------------------------------------

influence {
  from     = [dp.version_handler, dp.file_and_syntax_admission, dp.schema_and_graph_resolver, dp.snapshot_selector, dp.core_assessment_engine, dp.local_owner_registry, dp.validation_presenter, dp.model_records_projector, dp.context_snapshot_builder, dp.navigation_guide_builder, dp.payload_embedder, dp.workbench_shell, dp.workbench_views, dp.se_text_catalog, dp.se_layout_engines, dp.se_canvas_controller, dp.se_d4_requirement_builder, dp.se_d5_decomposition_builder, dp.se_d6_rtm_builder, dp.se_d9_module_structure_builder, dp.se_d13_measures_tree_builder, dp.se_d14_junction_builder, dp.source_text_projector, dp.source_panel, dp.color_theme_switcher]
  to       = fr.parse_diagram_request
  effect   = "none"
  because  = "Diagram CLI argument parsing runs before any file access, validation stage, payload builder, or workbench code."
  under    = workload.semantic_changes
  holds_if = [assumption.fixed_stage_contracts]
  cites    = source.diagram_plan
}

influence {
  from             = [dp.version_handler, dp.file_and_syntax_admission, dp.schema_and_graph_resolver, dp.snapshot_selector, dp.core_assessment_engine, dp.local_owner_registry, dp.validation_presenter]
  to               = fr.bridge_validated_snapshot
  effect           = "material"
  mechanism        = "runDiagram calls validate.Run for every operating context (exercising admission, selection, assessment, owners, composition, and tool version) and delegates the requested context's blocked core diagnostics to report.Render."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = [source.diagram_plan, source.workbench_plan]
}

influence {
  from     = [dp.model_records_projector, dp.context_snapshot_builder, dp.navigation_guide_builder, dp.payload_embedder, dp.workbench_shell, dp.workbench_views, dp.se_text_catalog, dp.se_layout_engines, dp.se_canvas_controller, dp.se_d4_requirement_builder, dp.se_d5_decomposition_builder, dp.se_d6_rtm_builder, dp.se_d9_module_structure_builder, dp.se_d13_measures_tree_builder, dp.se_d14_junction_builder, dp.source_text_projector, dp.source_panel, dp.color_theme_switcher]
  to       = fr.bridge_validated_snapshot
  effect   = "none"
  because  = "Payload builders and the client workbench run strictly after snapshot gating and never alter validate.Run or blocked-assessment diagnostics."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.diagram_plan
}

influence {
  from     = [dp.version_handler, dp.file_and_syntax_admission, dp.schema_and_graph_resolver, dp.snapshot_selector, dp.core_assessment_engine, dp.local_owner_registry, dp.validation_presenter, dp.model_records_projector, dp.context_snapshot_builder, dp.navigation_guide_builder, dp.payload_embedder, dp.workbench_shell, dp.workbench_views, dp.se_text_catalog, dp.se_layout_engines, dp.se_canvas_controller, dp.se_d4_requirement_builder, dp.se_d5_decomposition_builder, dp.se_d6_rtm_builder, dp.se_d9_module_structure_builder, dp.se_d13_measures_tree_builder, dp.se_d14_junction_builder, dp.source_text_projector, dp.source_panel, dp.color_theme_switcher]
  to       = fr.deliver_diagram_bytes
  effect   = "none"
  because  = "deliverDiagram treats the rendered HTML buffer as opaque bytes and depends only on the output path from diagram_arg_parser."
  under    = workload.semantic_changes
  holds_if = [assumption.fixed_stage_contracts]
  cites    = source.diagram_plan
}

# ---------------------------------------------------------------------------
# 11-14. Payload builder leaves (Scope E: dp.diagram_view_builder)
# ---------------------------------------------------------------------------

influence {
  from             = [dp.file_and_syntax_admission, dp.schema_and_graph_resolver, dp.snapshot_selector, dp.core_assessment_engine, dp.diagram_assessment_bridge]
  to               = fr.project_model_records
  effect           = "material"
  mechanism        = "The records projection reads source file paths, resolved graph records, and the selected candidate's active sets from the bridged validate.Result, and the assessment package gives it the leaf sets, the inherited needs of each FR, and the feasibility of each candidate."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = [source.diagram_plan, source.workbench_plan]
}

influence {
  from     = [dp.version_handler, dp.local_owner_registry, dp.validation_presenter, dp.diagram_arg_parser, dp.buffered_diagram_sink, dp.payload_embedder, dp.workbench_shell, dp.workbench_views, dp.se_text_catalog, dp.se_layout_engines, dp.se_canvas_controller, dp.se_d4_requirement_builder, dp.se_d5_decomposition_builder, dp.se_d6_rtm_builder, dp.se_d9_module_structure_builder, dp.se_d13_measures_tree_builder, dp.se_d14_junction_builder, dp.source_panel, dp.color_theme_switcher]
  to       = fr.project_model_records
  effect   = "none"
  because  = "The records projection copies declared records and hierarchy numbers and does not read the tool version, owner outcomes, finding severities, report formatting, CLI paths, or any client-side code."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = [source.diagram_plan, source.workbench_plan]
}

influence {
  from             = [dp.file_and_syntax_admission, dp.schema_and_graph_resolver, dp.snapshot_selector, dp.core_assessment_engine, dp.local_owner_registry, dp.validation_presenter, dp.diagram_assessment_bridge]
  to               = fr.build_context_snapshots
  effect           = "material"
  mechanism        = "Each snapshot is derived from the per-context validate.Result: input and syntax findings, the selected Snapshot, scopes, candidates, impacts, owner outcomes, and the profile-mapped, sorted composed findings."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = [source.diagram_plan, source.systems_plan, source.workbench_plan]
}

influence {
  from     = [dp.version_handler, dp.diagram_arg_parser, dp.buffered_diagram_sink, dp.payload_embedder, dp.workbench_shell, dp.workbench_views, dp.se_text_catalog, dp.se_layout_engines, dp.se_canvas_controller, dp.se_d4_requirement_builder, dp.se_d5_decomposition_builder, dp.se_d6_rtm_builder, dp.se_d9_module_structure_builder, dp.se_d13_measures_tree_builder, dp.se_d14_junction_builder, dp.source_panel, dp.color_theme_switcher]
  to       = fr.build_context_snapshots
  effect   = "none"
  because  = "Snapshots read only each context's validate.Result and the projected records, independent of version identity, CLI paths, byte delivery, and client-side code."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = [source.diagram_plan, source.workbench_plan]
}

influence {
  from             = [dp.version_handler, dp.diagram_arg_parser, dp.schema_and_graph_resolver, dp.snapshot_selector, dp.validation_presenter, dp.diagram_assessment_bridge]
  to               = fr.build_navigation_presets
  effect           = "material"
  mechanism        = "Navigation data records the tool version, the profile, and the candidate that the validation result echoes, and the requested context that becomes the initially active snapshot; the branch presets walk the resolved graph along the active FRs and DPs, and each bridged run gives one context entry, with the first composed finding as the reason when it is blocked."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.workbench_plan
}

influence {
  from     = [dp.file_and_syntax_admission, dp.core_assessment_engine, dp.local_owner_registry, dp.buffered_diagram_sink, dp.payload_embedder, dp.workbench_shell, dp.workbench_views, dp.se_text_catalog, dp.se_layout_engines, dp.se_canvas_controller, dp.se_d4_requirement_builder, dp.se_d5_decomposition_builder, dp.se_d6_rtm_builder, dp.se_d9_module_structure_builder, dp.se_d13_measures_tree_builder, dp.se_d14_junction_builder, dp.source_panel, dp.color_theme_switcher]
  to       = fr.build_navigation_presets
  effect   = "none"
  because  = "Navigation presets read the resolved graph, the active sets, the projected leaf IDs, the context snapshots, and the request echo; source bytes, assessment conclusions, and owner outcomes reach them only through those, and byte delivery and client code never do."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.workbench_plan
}

influence {
  from             = [dp.file_and_syntax_admission, dp.validation_presenter, dp.diagram_assessment_bridge]
  to               = fr.project_source_texts
  effect           = "material"
  mechanism        = "Admission reads the core file bytes under their display paths, the validation result exposes those admitted sources, and the bridge hands the active run's result to diagram.Build."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.workbench_source_and_theme
}

influence {
  from     = [dp.version_handler, dp.schema_and_graph_resolver, dp.snapshot_selector, dp.core_assessment_engine, dp.local_owner_registry, dp.diagram_arg_parser, dp.buffered_diagram_sink, dp.payload_embedder, dp.workbench_shell, dp.workbench_views, dp.se_text_catalog, dp.se_layout_engines, dp.se_canvas_controller, dp.se_d4_requirement_builder, dp.se_d5_decomposition_builder, dp.se_d6_rtm_builder, dp.se_d9_module_structure_builder, dp.se_d13_measures_tree_builder, dp.se_d14_junction_builder, dp.source_panel, dp.color_theme_switcher]
  to       = fr.project_source_texts
  effect   = "none"
  because  = "The source texts are the admitted bytes as read, independent of version identity, decoding, selection, assessment, owner outcomes, CLI paths, byte delivery, and client-side code."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.workbench_source_and_theme
}

# ---------------------------------------------------------------------------
# 15-19. Workbench renderer leaves (Scope F: dp.embedded_html_renderer)
# ---------------------------------------------------------------------------

influence {
  from             = [dp.version_handler, dp.navigation_guide_builder]
  to               = fr.embed_workbench_payload
  effect           = "material"
  mechanism        = "The document template writes the tool version into the generator meta tag and the page title into the title element, and it reads both from the navigation data."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = [source.diagram_plan, source.workbench_plan]
}

influence {
  from     = [dp.file_and_syntax_admission, dp.schema_and_graph_resolver, dp.snapshot_selector, dp.core_assessment_engine, dp.local_owner_registry, dp.validation_presenter, dp.diagram_arg_parser, dp.diagram_assessment_bridge, dp.buffered_diagram_sink, dp.model_records_projector, dp.context_snapshot_builder, dp.se_text_catalog, dp.se_layout_engines, dp.se_canvas_controller, dp.se_d4_requirement_builder, dp.se_d5_decomposition_builder, dp.se_d6_rtm_builder, dp.se_d9_module_structure_builder, dp.se_d13_measures_tree_builder, dp.se_d14_junction_builder, dp.source_text_projector]
  to       = fr.embed_workbench_payload
  effect   = "none"
  because  = "The embedder serializes any payload value with the same escaping and inlines the script as opaque text, so records, snapshots, source texts, validation stages, CLI parsing, and the contents of the client script do not change the embedding rules."
  under    = workload.semantic_changes
  holds_if = [assumption.fixed_stage_contracts]
  cites    = source.workbench_plan
}

influence {
  from             = [dp.model_records_projector, dp.context_snapshot_builder, dp.navigation_guide_builder]
  to               = fr.render_workbench_shell
  effect           = "material"
  mechanism        = "The search and the reading panel index payload records, the context switcher lists and swaps payload snapshots, and the finding texts and the page identity come from the navigation presets."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.workbench_plan
}

influence {
  from     = [dp.version_handler, dp.file_and_syntax_admission, dp.schema_and_graph_resolver, dp.snapshot_selector, dp.core_assessment_engine, dp.local_owner_registry, dp.validation_presenter, dp.diagram_arg_parser, dp.diagram_assessment_bridge, dp.buffered_diagram_sink, dp.se_text_catalog, dp.se_layout_engines, dp.se_canvas_controller, dp.se_d4_requirement_builder, dp.se_d5_decomposition_builder, dp.se_d6_rtm_builder, dp.se_d9_module_structure_builder, dp.se_d13_measures_tree_builder, dp.se_d14_junction_builder, dp.source_text_projector]
  to       = fr.render_workbench_shell
  effect   = "none"
  because  = "The shell reads only the embedded payload and its own registry; it indexes the source texts by file name for the source panel and the overview and shows none of them itself; validation stages, CLI parsing, byte delivery, and registered diagram code reach it only through the payload."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.workbench_plan
}

influence {
  from             = [dp.model_records_projector, dp.context_snapshot_builder, dp.navigation_guide_builder, dp.source_text_projector]
  to               = fr.render_workbench_views
  effect           = "material"
  mechanism        = "Each view renders payload records and the active snapshot, the overview lists the spec files with their lengths and shows the fingerprint of their texts, and the findings and the overview read the guide text, the tool version, and the profile of the navigation presets."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.workbench_plan
}

influence {
  from     = [dp.version_handler, dp.file_and_syntax_admission, dp.schema_and_graph_resolver, dp.snapshot_selector, dp.core_assessment_engine, dp.local_owner_registry, dp.validation_presenter, dp.diagram_arg_parser, dp.diagram_assessment_bridge, dp.buffered_diagram_sink, dp.se_text_catalog, dp.se_layout_engines, dp.se_canvas_controller, dp.se_d4_requirement_builder, dp.se_d5_decomposition_builder, dp.se_d6_rtm_builder, dp.se_d9_module_structure_builder, dp.se_d13_measures_tree_builder, dp.se_d14_junction_builder]
  to       = fr.render_workbench_views
  effect   = "none"
  because  = "The twelve views read only the embedded payload and shell services and never the validation stages, CLI parsing, byte delivery, or the SE diagram code."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.workbench_plan

}

influence {
  from             = [dp.model_records_projector, dp.source_text_projector]
  to               = fr.show_record_source
  effect           = "material"
  mechanism        = "The panel opens a record at the file, start line, and end line that the records projection emits, and shows the payload source text that carries that file name."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.workbench_source_and_theme
}

influence {
  from     = [dp.version_handler, dp.file_and_syntax_admission, dp.schema_and_graph_resolver, dp.snapshot_selector, dp.core_assessment_engine, dp.local_owner_registry, dp.validation_presenter, dp.diagram_arg_parser, dp.diagram_assessment_bridge, dp.buffered_diagram_sink, dp.context_snapshot_builder, dp.navigation_guide_builder, dp.se_text_catalog, dp.se_layout_engines, dp.se_canvas_controller, dp.se_d4_requirement_builder, dp.se_d5_decomposition_builder, dp.se_d6_rtm_builder, dp.se_d9_module_structure_builder, dp.se_d13_measures_tree_builder, dp.se_d14_junction_builder]
  to       = fr.show_record_source
  effect   = "none"
  because  = "The panel reads only record locations and source texts from the embedded payload; validation stages and CLI parsing reach it only through those payload fields, and snapshots, navigation presets, and the SE diagram code never feed it."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.workbench_source_and_theme
}

influence {
  from             = [dp.se_layout_engines, dp.se_canvas_controller, dp.se_d4_requirement_builder, dp.se_d5_decomposition_builder, dp.se_d6_rtm_builder, dp.se_d9_module_structure_builder, dp.se_d13_measures_tree_builder, dp.se_d14_junction_builder]
  to               = fr.switch_color_theme
  effect           = "material"
  mechanism        = "The shared tree renderer, the canvas and its PNG export background, and each SE builder choose the token of every fill, stroke, and text color they draw; a literal color or a low-contrast token pair breaks one of the themes."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.workbench_source_and_theme
}

influence {
  from     = [dp.version_handler, dp.file_and_syntax_admission, dp.schema_and_graph_resolver, dp.snapshot_selector, dp.core_assessment_engine, dp.local_owner_registry, dp.validation_presenter, dp.diagram_arg_parser, dp.diagram_assessment_bridge, dp.buffered_diagram_sink, dp.model_records_projector, dp.context_snapshot_builder, dp.navigation_guide_builder, dp.source_text_projector, dp.se_text_catalog]
  to       = fr.switch_color_theme
  effect   = "none"
  because  = "The payload carries no color, and validation stages, CLI parsing, byte delivery, and the plain-English diagram catalog draw nothing, so none of them sets a theme color or the theme choice."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.workbench_source_and_theme
}

# ---------------------------------------------------------------------------
# 20-22. SE subsystem leaves (Scope G: dp.systems_diagrams_subsystem)
# ---------------------------------------------------------------------------

influence {
  from     = [dp.version_handler, dp.file_and_syntax_admission, dp.schema_and_graph_resolver, dp.snapshot_selector, dp.core_assessment_engine, dp.local_owner_registry, dp.validation_presenter, dp.diagram_arg_parser, dp.diagram_assessment_bridge, dp.buffered_diagram_sink, dp.model_records_projector, dp.context_snapshot_builder, dp.navigation_guide_builder, dp.payload_embedder, dp.workbench_shell, dp.workbench_views, dp.se_d4_requirement_builder, dp.se_d5_decomposition_builder, dp.se_d6_rtm_builder, dp.se_d9_module_structure_builder, dp.se_d13_measures_tree_builder, dp.se_d14_junction_builder, dp.source_text_projector, dp.source_panel, dp.color_theme_switcher]
  to       = fr.se_diagram_explanations
  effect   = "none"
  because  = "The explanation catalog is a static, model-independent table of plain-English diagram descriptions."
  under    = workload.semantic_changes
  holds_if = [assumption.fixed_stage_contracts]
  cites    = source.systems_plan
}

influence {
  from     = [dp.version_handler, dp.file_and_syntax_admission, dp.schema_and_graph_resolver, dp.snapshot_selector, dp.core_assessment_engine, dp.local_owner_registry, dp.validation_presenter, dp.diagram_arg_parser, dp.diagram_assessment_bridge, dp.buffered_diagram_sink, dp.model_records_projector, dp.context_snapshot_builder, dp.navigation_guide_builder, dp.payload_embedder, dp.workbench_shell, dp.workbench_views, dp.se_d4_requirement_builder, dp.se_d5_decomposition_builder, dp.se_d6_rtm_builder, dp.se_d9_module_structure_builder, dp.se_d13_measures_tree_builder, dp.se_d14_junction_builder, dp.source_text_projector, dp.source_panel, dp.color_theme_switcher]
  to       = fr.se_geometric_layouts
  effect   = "none"
  because  = "The tree and graph layout functions are pure model-free geometric engines over abstract nodes and edges."
  under    = workload.semantic_changes
  holds_if = [assumption.fixed_stage_contracts]
  cites    = source.systems_plan
}

influence {
  from             = [dp.workbench_shell, dp.se_d4_requirement_builder, dp.se_d5_decomposition_builder, dp.se_d6_rtm_builder, dp.se_d9_module_structure_builder, dp.se_d13_measures_tree_builder, dp.se_d14_junction_builder]
  to               = fr.se_diagram_canvas
  effect           = "material"
  mechanism        = "Each diagram registers its tab with the shell for routing, print, and opening records, the canvas draws the drawing specifications of D4, D13, and D14, and every builder decides whether its tab has data or shows a gap."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.workbench_plan
}

influence {
  from     = [dp.version_handler, dp.file_and_syntax_admission, dp.schema_and_graph_resolver, dp.snapshot_selector, dp.core_assessment_engine, dp.local_owner_registry, dp.validation_presenter, dp.diagram_arg_parser, dp.diagram_assessment_bridge, dp.buffered_diagram_sink, dp.model_records_projector, dp.context_snapshot_builder, dp.navigation_guide_builder, dp.payload_embedder, dp.workbench_views, dp.source_text_projector, dp.source_panel, dp.color_theme_switcher]
  to       = fr.se_diagram_canvas
  effect   = "none"
  because  = "The canvas reads only builder drawing specifications and shell services, not the payload, validation stages, CLI parsing, the twelve workbench views, or the source panel, and theme tokens set only the colors of the drawing."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.workbench_plan
}

# ---------------------------------------------------------------------------
# 23-28. Six SE Diagram Builder leaves (Scope H: dp.se_diagram_builders)
# ---------------------------------------------------------------------------

# --- D4: Requirement Diagram (payload records, snapshot cycles and checks, focus presets, graph layout) ---
influence {
  from             = [dp.payload_embedder, dp.model_records_projector, dp.context_snapshot_builder, dp.navigation_guide_builder, dp.workbench_shell, dp.se_layout_engines]
  to               = fr.se_d4_requirement_diagram
  effect           = "material"
  mechanism        = "D4 reads the parsed payload records and inherited needs through the payload indexes and text parts of the shell, uses the snapshot cycles and the navigation focus presets to choose its subject, marks criteria that the snapshot does not verify, and places boxes with the graph layout."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = [source.systems_plan, source.workbench_plan]
}

influence {
  from     = [dp.version_handler, dp.file_and_syntax_admission, dp.schema_and_graph_resolver, dp.snapshot_selector, dp.core_assessment_engine, dp.local_owner_registry, dp.validation_presenter, dp.diagram_arg_parser, dp.diagram_assessment_bridge, dp.buffered_diagram_sink, dp.workbench_views, dp.se_text_catalog, dp.se_canvas_controller, dp.source_text_projector, dp.source_panel, dp.color_theme_switcher]
  to       = fr.se_d4_requirement_diagram
  effect   = "none"
  because  = "D4 reads only the embedded payload records, the shell's indexes over them, and the layout function, never the source texts; validation stages and CLI parsing reach it through the payload, and the views, prose catalog, canvas, and source panel never feed the builder; theme tokens set only its colors."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.workbench_plan
}

# --- D5: Functional Decomposition Tree (payload hierarchy, snapshot order, and selection; page grid) ---
influence {
  from             = [dp.payload_embedder, dp.model_records_projector, dp.context_snapshot_builder, dp.workbench_shell]
  to               = fr.se_d5_decomposition_tree
  effect           = "material"
  mechanism        = "D5 reads the payload records through the shell's indexes, follows the active snapshot's design order, and draws the walk to the part that the shell holds as the selection."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = [source.systems_plan, source.workbench_plan]
}

influence {
  from     = [dp.version_handler, dp.file_and_syntax_admission, dp.schema_and_graph_resolver, dp.snapshot_selector, dp.core_assessment_engine, dp.local_owner_registry, dp.validation_presenter, dp.diagram_arg_parser, dp.diagram_assessment_bridge, dp.buffered_diagram_sink, dp.navigation_guide_builder, dp.workbench_views, dp.se_text_catalog, dp.se_canvas_controller, dp.source_text_projector, dp.source_panel, dp.color_theme_switcher, dp.se_layout_engines]
  to       = fr.se_d5_decomposition_tree
  effect   = "none"
  because  = "D5 reads only payload records, the snapshot order, and the selection, places its rows with the page grid, and uses no shared layout, navigation preset, source text, view, prose, canvas, or source panel output; theme tokens set only its colors."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.workbench_plan
}

# --- D6: Requirements Traceability Matrix (payload records and verified criteria; table, no layout) ---
influence {
  from             = [dp.payload_embedder, dp.model_records_projector, dp.context_snapshot_builder, dp.workbench_shell]
  to               = fr.se_d6_rtm
  effect           = "material"
  mechanism        = "D6 reads payload records for the stakeholder-to-scenario chain through the shell's indexes and the active snapshot's order and verified criteria, keeps the rows of the shell's shared branch filter, and marks the row of the part that the shell holds as the selection."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = [source.systems_plan, source.workbench_plan]
}

influence {
  from     = [dp.version_handler, dp.file_and_syntax_admission, dp.schema_and_graph_resolver, dp.snapshot_selector, dp.core_assessment_engine, dp.local_owner_registry, dp.validation_presenter, dp.diagram_arg_parser, dp.diagram_assessment_bridge, dp.buffered_diagram_sink, dp.navigation_guide_builder, dp.workbench_views, dp.se_text_catalog, dp.se_layout_engines, dp.se_canvas_controller, dp.source_text_projector, dp.source_panel, dp.color_theme_switcher]
  to       = fr.se_d6_rtm
  effect   = "none"
  because  = "The RTM is a table over payload records, verified criteria, and the selection, and uses neither geometry layout, navigation presets, source texts, views, prose, canvas, nor source panel output; theme tokens set only its colors."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.workbench_plan
}

# --- D9: Module Structure Diagram (payload module and flow records and selection; own lanes and layers) ---
influence {
  from             = [dp.payload_embedder, dp.model_records_projector, dp.workbench_shell]
  to               = fr.se_d9_module_structure
  effect           = "material"
  mechanism        = "D9 reads the payload's declared module and flow records, and draws the neighbors or the steps of the module or flow that the shell holds as the selection."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = [source.systems_plan, source.workbench_plan]
}

influence {
  from     = [dp.version_handler, dp.file_and_syntax_admission, dp.schema_and_graph_resolver, dp.snapshot_selector, dp.core_assessment_engine, dp.local_owner_registry, dp.validation_presenter, dp.diagram_arg_parser, dp.diagram_assessment_bridge, dp.buffered_diagram_sink, dp.context_snapshot_builder, dp.navigation_guide_builder, dp.workbench_views, dp.se_text_catalog, dp.se_canvas_controller, dp.source_text_projector, dp.source_panel, dp.color_theme_switcher, dp.se_layout_engines]
  to       = fr.se_d9_module_structure
  effect   = "none"
  because  = "Module containment and contracts are declared facts independent of any context's assessment, and D9 places its own lanes and layers and uses no shared layout, navigation preset, source text, view, prose, canvas, or source panel output; theme tokens set only its colors."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.workbench_plan
}

# --- D13: Measures Tree (payload criteria, snapshot order, conditions, and checks, tree layout) ---
influence {
  from             = [dp.payload_embedder, dp.model_records_projector, dp.context_snapshot_builder, dp.workbench_shell, dp.se_layout_engines]
  to               = fr.se_d13_measures_tree
  effect           = "material"
  mechanism        = "D13 reads the payload's criteria and allocated_from links through the shell's indexes, keeps the criteria that apply in the active snapshot, follows its design order, marks the criteria that it does not verify, and places nodes with the tree layout."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = [source.systems_plan, source.workbench_plan]
}

influence {
  from     = [dp.version_handler, dp.file_and_syntax_admission, dp.schema_and_graph_resolver, dp.snapshot_selector, dp.core_assessment_engine, dp.local_owner_registry, dp.validation_presenter, dp.diagram_arg_parser, dp.diagram_assessment_bridge, dp.buffered_diagram_sink, dp.navigation_guide_builder, dp.workbench_views, dp.se_text_catalog, dp.se_canvas_controller, dp.source_text_projector, dp.source_panel, dp.color_theme_switcher]
  to       = fr.se_d13_measures_tree
  effect   = "none"
  because  = "D13 reads only payload records, the active snapshot, and the shell's indexes over them, and uses no navigation preset, source text, view, prose, canvas, or source panel output; validation stages reach it through the payload, and theme tokens set only its colors."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.workbench_plan
}

# --- D14: Module Junction Diagram (payload junction kinds and their guide text, tree layout) ---
influence {
  from             = [dp.payload_embedder, dp.model_records_projector, dp.context_snapshot_builder, dp.navigation_guide_builder, dp.workbench_shell, dp.se_layout_engines]
  to               = fr.se_d14_module_junction
  effect           = "material"
  mechanism        = "D14 draws the S/C/F/? junction kinds delivered in the active snapshot, names scope members from the payload records through the shell's indexes, explains each junction in its table with the guide text of the navigation data, and places boxes with the tree layout."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = [source.systems_plan, source.workbench_plan]
}

influence {
  from     = [dp.version_handler, dp.file_and_syntax_admission, dp.schema_and_graph_resolver, dp.snapshot_selector, dp.core_assessment_engine, dp.local_owner_registry, dp.validation_presenter, dp.diagram_arg_parser, dp.diagram_assessment_bridge, dp.buffered_diagram_sink, dp.workbench_views, dp.se_text_catalog, dp.se_canvas_controller, dp.source_text_projector, dp.source_panel, dp.color_theme_switcher]
  to       = fr.se_d14_module_junction
  effect   = "none"
  because  = "D14 reads only the payload's junction kinds, records, and guide text, the shell's indexes over them, and the layout function, and uses no source text, view, prose, canvas, or source panel output; theme tokens set only its colors."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.workbench_plan
}
