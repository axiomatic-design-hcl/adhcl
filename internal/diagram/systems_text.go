package diagram

import (
	"fmt"
	"strings"
)

// About is the fixed explanation of one systems engineering diagram. Each field
// holds short paragraphs.
type About struct {
	What, How, Who []string
	Guide          string // anchor of the guide entry for the SE term, or empty
}

// DiagramInfo names one systems engineering diagram and says where it lives.
type DiagramInfo struct {
	Number, Name, Reader string
	Home                 string // ID of the tab whose view the diagram extends; empty for the systems tab
	About                About
}

// Anchor is the ID of the element that holds the diagram, on any tab.
func (d DiagramInfo) Anchor() string { return "se-" + strings.ToLower(d.Number) }

// Summary is the first sentence of "What it is", for the index card.
func (d DiagramInfo) Summary() string {
	first := d.About.What[0]
	if sentence, _, found := strings.Cut(first, ". "); found {
		return sentence + "."
	}
	return first
}

// diagramInfos lists the fourteen diagrams in index order. The text follows the
// simple-english rules of the page.
var diagramInfos = []DiagramInfo{
	{Number: "D1", Name: "Domain mapping matrix (DMM)", Reader: "Architect", Home: tabArchitecture, About: About{Guide: "g-se-dmm",
		What: []string{"A domain mapping matrix (DMM) links the items of two domains. Here the rows are leaf functional requirements (FRs) and the columns are leaf design parameters (DPs). In Axiomatic Design this matrix is the master design matrix. X means that the DP changes whether the FR meets its criteria. 0 means that the model states a reason why it does not. ? means that no effect is declared."},
		How:  []string{"Read across a row to see every design choice that can move one outcome. Read down a column to see every outcome that one design choice can move. An X off the diagonal is a cross effect. Each cross effect is a reason to set the DPs in a fixed order or to change the design. Each ? is a question for the team. Hover a cell to read its mechanism or its reason."},
		Who:  []string{"Software architects and systems engineers who check independence. Reviewers who want one picture of the whole design."}}},
	{Number: "D2", Name: "Design structure matrix (DSM)", Reader: "Architect, engineering lead", About: About{Guide: "g-se-dsm",
		What: []string{"A design structure matrix (DSM) is a square matrix with the same items on both axes. Here the items are the leaf design parameters (DPs). A mark in row A, column B means that DP B also changes the FR that DP A controls. So you must settle DP B before you tune DP A. The tool derives this matrix from the FR × DP matrix and the control pairing. It is not authored."},
		How:  []string{"Marks below the diagonal follow the design order. Marks above the diagonal are feedback. A block of marks around the diagonal is a cycle: those DPs must be tuned together. Use the matrix to plan the build order, to find modules that teams can build in parallel, and to find the cycles that need a coupling record."},
		Who:  []string{"Software architects and engineering leads who plan the order of work. Systems engineers who use DSM tools and methods."}}},
	{Number: "D3", Name: "Multi-domain matrix (MDM)", Reader: "Systems engineer", About: About{Guide: "g-se-mdm",
		What: []string{"A multi-domain matrix (MDM) puts several domains on one square grid. Each block of the grid links two domains. Here the domains are needs, FRs, DPs, PVs, modules, states, and scenarios. Each block shows one kind of declared link, for example \"DP realized by module\"."},
		How:  []string{"Use the MDM to see the whole model in one place. Find empty blocks, which mean that a kind of link is missing everywhere. Find rows or columns with no mark, which are items with no link of that kind. Open one block to see its cells."},
		Who:  []string{"Systems engineers and reviewers who check that the model is complete. Tool builders who check the model graph."}}},
	{Number: "D4", Name: "Requirement diagram", Reader: "Systems engineer, product manager", About: About{Guide: "g-se-req",
		What: []string{"A requirement diagram draws requirements as boxes and their relations as labeled arrows. It uses the relation names of SysML: trace, derive, refine, satisfy, and verify. It is not a SysML model file. Here a need traces to a root FR. A child FR derives from its parent FR through the parent DP. A criterion refines its FR. A DP satisfies the FR that it controls. A scenario verifies a criterion. A constraint limits an FR or a DP."},
		How:  []string{"Start at a need on the left and follow the arrows to the right. Check that each FR has a criterion, a DP that satisfies it, and a scenario that verifies it. A box with no arrow to its right is a gap. Use one diagram for each top-level FR when you review one capability with its owner."},
		Who:  []string{"Systems engineers and requirement engineers. Product managers who own the FRs. Reviewers who know SysML."}}},
	{Number: "D5", Name: "Functional decomposition tree", Reader: "Everyone", About: About{Guide: "g-se-tree",
		What: []string{"A functional decomposition tree breaks one top function into smaller functions, level by level. In Axiomatic Design the FR tree and the DP tree grow together. Each DP is decomposed into the child FRs that it creates. This back-and-forth is called zigzagging. The tree shows both hierarchies side by side, with the hierarchy numbers such as 1.2.1."},
		How:  []string{"Read the FR tree to see what the system must do at each level. Read the DP tree to see the design choice at each level. Follow a zigzag arrow from a DP to the child FRs that it creates. A leaf with no children is where the design is detailed enough to build. A non-leaf DP with no child FRs is a gap in the decomposition."},
		Who:  []string{"Everyone. Business leads and product managers read the top levels. Architects and engineers read the lower levels."}}},
	{Number: "D6", Name: "Requirements traceability matrix (RTM)", Reader: "Tester, reviewer", Home: tabTrace, About: About{Guide: "g-se-rtm",
		What: []string{"A requirements traceability matrix (RTM) is a table with one row for each acceptance criterion. Each row follows the links from the stakeholder need to the requirement, the design choice, the implementation, the test, and the evidence. The trace table has one row for each leaf FR. This matrix has one row for each criterion, which is the unit that a test checks."},
		How:  []string{"Read a row from left to right to see how one acceptance condition is met and checked. Scan a column for gaps. A row with no scenario is not tested. A row with no evidence has no recorded result. Use the matrix in audits and in release reviews."},
		Who:  []string{"Testers and quality leads. Reviewers and auditors who must show that each requirement is designed, built, and checked. Program managers who track open items."}}},
	{Number: "D7", Name: "Verification cross-reference matrix (VCRM)", Reader: "Tester, quality lead", About: About{Guide: "g-se-vcrm",
		What: []string{"A verification cross-reference matrix (VCRM) shows which test checks which requirement. Here the rows are acceptance criteria and the columns are scenarios. A mark means that the scenario lists the criterion in verifies. The columns also show the kind of each scenario: change, operational, or failure."},
		How:  []string{"Find each row with no mark. That criterion has no planned check. Find each column with no mark. That scenario checks no stated criterion. Use the scenario kind to see whether you test only normal operation, or also changes and failures. The matrix shows planned checks. It does not show results.", "The language has no field for the verification method, such as test, analysis, inspection, or demonstration. So the matrix has no method column, and it does not guess a method from the scenario kind."},
		Who:  []string{"Testers and quality leads who plan verification. Reviewers who check test coverage before a release."}}},
	{Number: "D8", Name: "Allocation matrix", Reader: "Architect, engineering lead", About: About{Guide: "g-se-alloc",
		What: []string{"An allocation matrix shows which part of the implementation carries each design choice. Here the rows are leaf design parameters (DPs). The columns are modules and process variables (PVs). A mark means that the module or the PV realizes the DP. A second table shows which DP owns each piece of state and which DPs read it."},
		How:  []string{"Each leaf DP needs at least one mark. A row with no mark is a design choice that nothing implements yet. A column with marks in many rows is a module that carries many choices. That module is a place where a change can spread. In the state table, a state read by many DPs needs an influence review, because shared state can create cross effects.", "A mark is a claim in the model. It does not prove that the implementation exists."},
		Who:  []string{"Software architects who assign design choices to modules. Engineering leads who assign modules to teams."}}},
	{Number: "D9", Name: "Module structure diagram", Reader: "Software engineer", About: About{Guide: "g-se-modules",
		What: []string{"A module structure diagram shows how the logical modules of the system nest. It is similar to a SysML block definition diagram. A composite module contains other modules. A realization module realizes one or more DPs. Each box lists the contract of the module: what it realizes, the state it owns, its inputs, its outputs, and its invariants."},
		How:  []string{"Read the boxes from the top to see the large parts of the system, then open each part. Check that each realization module names its DPs and that each module has a contract. Use the diagram when you split work between teams or when you plan a package layout."},
		Who:  []string{"Software engineers and engineering leads. Architects who review the module boundaries."}}},
	{Number: "D10", Name: "Module dependency N² chart", Reader: "Software engineer, architect", About: About{Guide: "g-se-n2",
		What: []string{"An N² chart places the modules on the diagonal of a square grid. A mark in row A, column B means that module A depends on module B. The chart is read like a DSM. It shows the declared dependencies of each module."},
		How:  []string{"Scan each row to see what a module needs. Scan each column to see what needs a module. A pair of marks that mirror each other across the diagonal is a cycle. A dependency cycle is an architecture fact. It does not alone mean that the FRs are coupled. Use the chart to plan the build order and to find modules that are hard to change."},
		Who:  []string{"Software engineers and architects. Engineering leads who plan the order of integration."}}},
	{Number: "D11", Name: "Change propagation matrix", Reader: "Architect, tester", Home: tabTrace, About: About{Guide: "g-se-change",
		What: []string{"A change propagation matrix shows what can change when one design choice changes. Here the rows are leaf DPs and the columns are leaf FRs. A means that the FR is affected through a material effect. ? means that the effect is unknown, so the tool cannot rule it out. Extra columns list the scenarios to run again and the modules and PVs to review. A second table compares the change scenarios in the model with this result."},
		How:  []string{"Before a change, find the row of the DP that you plan to change. Run again every scenario in that row. Ask the owners of each ? FR to confirm or rule out the effect. In the second table, a scenario that expects an FR to stay unaffected while the matrix says A is a point to discuss. Either the scenario or an influence is wrong."},
		Who:  []string{"Software architects who judge the risk of a change. Testers who choose which tests to run again. Program managers who plan change work."}}},
	{Number: "D12", Name: "Trade study table", Reader: "Program manager, architect", About: About{Guide: "g-se-trade",
		What: []string{"A trade study compares alternative designs against the same requirements. Here each decision is one trade study. The columns are the candidates. The rows are the FRs that the decision addresses, with their criteria. Each cell names the DPs of the candidate that control the FR. The last rows give the evidence and the information content. Information content measures the chance of success: a lower value is better."},
		How:  []string{"Compare the candidates row by row. A candidate with no DP for an FR does not address that FR. Compare information content only where the tool shows an estimate from qualified evidence. Without evidence, the table says \"Insufficient evidence\", and the selection stays provisional. The table does not give weights or scores, because the language does not hold them."},
		Who:  []string{"Program managers and product owners who approve a decision. Architects who propose the candidates."}}},
	{Number: "D13", Name: "Measures tree", Reader: "Product manager, quality lead", About: About{Guide: "g-se-moe",
		What: []string{"A measures tree shows how a high-level acceptance condition breaks down into lower-level conditions. Systems engineering calls the top level measures of effectiveness (MoE) and the lower levels measures of performance (MoP). Here a node is a criterion. A child criterion names its parent through allocated_from. A leaf with a metric, an operator, a value, and a unit is a measurable target."},
		How:  []string{"Start at a criterion of a top FR. Follow it down to the measurable targets that support it. A criterion with a statement but no metric is a target that no one can measure yet. An allocation link records the split. It does not prove that meeting the children meets the parent. That needs a separate argument."},
		Who:  []string{"Product managers who own the acceptance conditions. Quality leads who define metrics. Systems engineers who track technical performance."}}},
	{Number: "D14", Name: "Module junction diagram", Reader: "Architect, engineering lead", Home: tabEngineering, About: About{Guide: "g-se-junction",
		What: []string{"A module junction diagram shows how the modules combine at each level of the design. It comes from Axiomatic Design, and it is close to a functional flow diagram. Each junction is a circle. S (summation) means that the modules are independent and you can combine them in any order. C (control) means that you must settle them in the design order. F (feedback) means that they adjust each other and the work can repeat. The tool derives the junction from the matrix classification."},
		How:  []string{"Read the diagram from left to right in the design order. At an S junction, teams can work in parallel. At a C junction, follow the arrows. At an F junction, plan for iteration and check that a coupling record states the stopping rule. A junction is a design sequence. It is a runtime order only when the module contracts require it."},
		Who:  []string{"Software architects and engineering leads who plan the build and the integration. Readers of the Axiomatic Design literature."}}},
}

// diagramInfo returns the fixed text of one diagram by its number, for example "D2".
func diagramInfo(number string) (DiagramInfo, error) {
	for _, info := range diagramInfos {
		if info.Number == number {
			return info, nil
		}
	}
	return DiagramInfo{}, fmt.Errorf("diagram: unknown diagram %q", number)
}

// SETerm is one guide entry for a systems engineering term.
type SETerm struct{ Anchor, Term, Meaning string }

// seTerms lists the guide entries. Each About block links to one of them.
var seTerms = []SETerm{
	{"g-se-dmm", "Domain mapping matrix (DMM)", "A matrix that links the items of two domains, here leaf FRs and leaf DPs. Axiomatic Design calls it the design matrix."},
	{"g-se-dsm", "Design structure matrix (DSM)", "A square matrix with the same items on both axes. A mark shows that one item depends on another."},
	{"g-se-mdm", "Multi-domain matrix (MDM)", "One square grid with several domains. Each block links two domains."},
	{"g-se-req", "Requirement diagram", "Boxes for requirements and labeled arrows for their relations: trace, derive, refine, satisfy, and verify."},
	{"g-se-tree", "Functional decomposition tree", "A tree that breaks one function into smaller functions, level by level."},
	{"g-se-rtm", "Requirements traceability matrix (RTM)", "A table that follows each requirement from the need to the design, the build, the test, and the evidence."},
	{"g-se-vcrm", "Verification cross-reference matrix (VCRM)", "A matrix that shows which test checks which requirement."},
	{"g-se-alloc", "Allocation matrix", "A matrix that shows which part of the implementation carries each design choice."},
	{"g-se-modules", "Module structure diagram", "A diagram of how modules nest, similar to a SysML block definition diagram."},
	{"g-se-n2", "N² chart", "A square grid with the parts on the diagonal. A mark shows that one part needs another."},
	{"g-se-change", "Change propagation matrix", "A matrix that shows what can change when one design choice changes."},
	{"g-se-trade", "Trade study", "A comparison of alternative designs against the same requirements."},
	{"g-se-moe", "Measure of effectiveness (MoE)", "A top-level acceptance condition, as the stakeholder sees it."},
	{"g-se-mop", "Measure of performance (MoP)", "A lower-level, measurable condition that supports a measure of effectiveness."},
	{"g-se-junction", "Junction", "The way modules combine at one level: S (summation), C (control), or F (feedback)."},
}
