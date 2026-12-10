//ff:func feature=tangl type=validator control=iteration dimension=1
//ff:what checkSpecRefAliasRefs — verifies a Definitions `as`/`타입` Spec reference's package alias is declared in See (TGV-010)
package validate

import (
	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/diag"
)

// checkSpecRefAliasRefs verifies that the package alias of every value
// definition's Spec constructor (`x` means 650 as `credit`.`Threshold`, or
// `, 타입 …`) was declared in the document's tangl:See section.
func checkSpecRefAliasRefs(doc *ast.Document) []error {
	aliases := seeAliasSet(doc)
	var errs []error
	for _, d := range doc.Defs {
		if r := d.SpecRef; r != nil && r.Alias != "" && !aliases[r.Alias] {
			errs = append(errs, errAt(doc.Path, orStmt(r.Span, defAt(d)), diag.CodeUndeclaredAlias, "definition %q: spec reference names undeclared package alias %q", d.Name, r.Alias))
		}
	}
	return errs
}
