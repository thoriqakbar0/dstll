package tsutils

import (
	"context"
	"fmt"

	ts "github.com/smacker/go-tree-sitter"
	tstypescript "github.com/smacker/go-tree-sitter/typescript/typescript"
)

const (
	tsNodeTypeAccessibilityModifier = "accessibility_modifier"
	tsNodeTypeFormalParameters      = "formal_parameters"
)

func getTypeScriptTypes(resultChan chan<- Result, fContent []byte) {
	query := `[
  (class_declaration) @class
  (interface_declaration) @interface
  (type_alias_declaration) @type
  (enum_declaration) @enum
]`
	results, err := getGenericResult(fContent, query, tstypescript.GetLanguage())
	resultChan <- Result{Results: results, Err: err}
}

func getTypeScriptFuncs(resultChan chan<- Result, fContent []byte) {
	parser := ts.NewParser()
	parser.SetLanguage(tstypescript.GetLanguage())

	tree, err := parser.ParseCtx(context.Background(), nil, fContent)
	if err != nil {
		resultChan <- Result{Err: err}
		return
	}

	rootNode := tree.RootNode()

	q, err := ts.NewQuery([]byte(`
[
  (function_declaration
    name: (identifier) @name
    type_parameters: (type_parameters)? @type-params
    parameters: (formal_parameters)? @params
    return_type: (type_annotation)? @return-type)
  (method_definition
    (accessibility_modifier)? @access-modifier
    name: (property_identifier) @name
    type_parameters: (type_parameters)? @type-params
    parameters: (formal_parameters)? @params
    return_type: (type_annotation)? @return-type)
]
`), tstypescript.GetLanguage())
	if err != nil {
		resultChan <- Result{Err: err}
		return
	}

	qc := ts.NewQueryCursor()

	qc.Exec(q, rootNode)

	var elements []string

	for {
		fMatch, cOk := qc.NextMatch()
		if !cOk {
			break
		}

		var accessModifier string
		var fName string
		var fTParams string
		var fParams string
		var fReturnT string

		for _, capture := range fMatch.Captures {
			fMatchedNode := capture.Node

			switch fMatchedNode.Type() {
			case tsNodeTypeAccessibilityModifier:
				accessModifier = fMatchedNode.Content(fContent) + " "
			case nodeTypeIdentifier, "property_identifier":
				fName = fMatchedNode.Content(fContent)
			case nodeTypeTypeParameters:
				fTParams = fMatchedNode.Content(fContent)
			case tsNodeTypeFormalParameters:
				fParams = fMatchedNode.Content(fContent)
			default:
				fReturnT = fMatchedNode.Content(fContent)
			}
		}
		if fName == "" {
			continue
		}
		if fName == "constructor" {
			elements = append(elements, fmt.Sprintf("constructor%s", fParams))
			continue
		}

		elem := fmt.Sprintf("%sfunction %s%s%s%s", accessModifier, fName, fTParams, fParams, fReturnT)
		elements = append(elements, elem)
	}
	resultChan <- Result{Results: elements}
}
