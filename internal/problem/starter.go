package problem

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// nodeComments shows the predefined node classes above the starter code that uses them.
var nodeComments = map[string]map[Kind]string{
	"python": {
		KindLinkedList: "# class ListNode:\n#     def __init__(self, val=0, next=None):\n#         self.val = val\n#         self.next = next\n",
		KindBinaryTree: "# class TreeNode:\n#     def __init__(self, val=0, left=None, right=None):\n#         self.val = val\n#         self.left = left\n#         self.right = right\n",
	},
	"java": {
		KindLinkedList: "// class ListNode {\n//     int val;\n//     ListNode next;\n//     ListNode() {}\n//     ListNode(int val) { this.val = val; }\n//     ListNode(int val, ListNode next) { this.val = val; this.next = next; }\n// }\n",
		KindBinaryTree: "// class TreeNode {\n//     int val;\n//     TreeNode left;\n//     TreeNode right;\n//     TreeNode() {}\n//     TreeNode(int val) { this.val = val; }\n//     TreeNode(int val, TreeNode left, TreeNode right) { this.val = val; this.left = left; this.right = right; }\n// }\n",
	},
	"cpp": {
		KindLinkedList: "// struct ListNode {\n//     int val;\n//     ListNode* next;\n//     ListNode(int val = 0, ListNode* next = nullptr) : val(val), next(next) {}\n// };\n",
		KindBinaryTree: "// struct TreeNode {\n//     int val;\n//     TreeNode* left;\n//     TreeNode* right;\n//     TreeNode(int val = 0, TreeNode* left = nullptr, TreeNode* right = nullptr) : val(val), left(left), right(right) {}\n// };\n",
	},
	"typescript": {
		KindLinkedList: "// class ListNode {\n//   val: number;\n//   next: ListNode | null;\n//   constructor(val = 0, next: ListNode | null = null) { this.val = val; this.next = next; }\n// }\n",
		KindBinaryTree: "// class TreeNode {\n//   val: number;\n//   left: TreeNode | null;\n//   right: TreeNode | null;\n//   constructor(val = 0, left: TreeNode | null = null, right: TreeNode | null = null) { this.val = val; this.left = left; this.right = right; }\n// }\n",
	},
	"javascript": {
		KindLinkedList: "// class ListNode {\n//   constructor(val = 0, next = null) { this.val = val; this.next = next; }\n// }\n",
		KindBinaryTree: "// class TreeNode {\n//   constructor(val = 0, left = null, right = null) { this.val = val; this.left = left; this.right = right; }\n// }\n",
	},
}

// StarterCode returns the code that the editor shows before the user has written anything.
func StarterCode(sig Signature, language string) (string, error) {
	comments, ok := nodeComments[language]
	if !ok {
		return "", fmt.Errorf("unknown language %q", language)
	}
	if err := checkSignature(sig); err != nil {
		return "", err
	}
	var b strings.Builder
	for _, kind := range []Kind{KindLinkedList, KindBinaryTree} {
		if uses(sig, kind) {
			b.WriteString("// Already defined:\n" + comments[kind])
		}
	}
	header := b.String()
	if language == "python" {
		header = strings.ReplaceAll(header, "// Already", "# Already")
	}
	if header != "" {
		header += "\n"
		if language == "python" {
			header += "\n"
		}
	}
	var body string
	switch language {
	case "python":
		body = pythonStarter(sig)
	case "java":
		body = javaStarter(sig)
	case "cpp":
		body = cppStarter(sig)
	default:
		body = scriptStarter(sig, language)
	}
	return header + body, nil
}

// checkSignature guards the generators against a signature that skipped schema validation.
func checkSignature(sig Signature) error {
	if sig.Name == "" || (sig.Kind != "function" && sig.Kind != "class") {
		return fmt.Errorf("signature %q has unknown kind %q", sig.Name, sig.Kind)
	}
	check := func(t Type) error {
		for _, x := range flatten(t) {
			switch x.Kind {
			case KindInt, KindLong, KindFloat, KindBool, KindString, KindLinkedList, KindBinaryTree, KindGraph, KindVoid:
			case KindList, KindNullable:
				if x.Of == nil {
					return fmt.Errorf("type %s needs an item type", x.Kind)
				}
			case KindMap:
				if x.Key == nil || x.Value == nil {
					return errors.New("type map needs a key and a value type")
				}
			default:
				return fmt.Errorf("unknown type %q", x.Kind)
			}
		}
		return nil
	}
	methods := []Method{{Params: sig.Params, Returns: sig.Returns}}
	if sig.Kind == "class" {
		methods = slices.Concat(sig.Methods, []Method{{Params: sig.Constructor, Returns: Type{Kind: KindVoid}}})
	}
	for _, m := range methods {
		if err := check(m.Returns); err != nil {
			return err
		}
		for _, p := range m.Params {
			if err := check(p.Type); err != nil {
				return fmt.Errorf("parameter %s: %w", p.Name, err)
			}
		}
	}
	return nil
}

// params renders each parameter with a language-specific function and joins the results.
func params(list []Param, language string, render func(name, typ string, t Type) string) string {
	parts := make([]string, len(list))
	for i, p := range list {
		parts[i] = render(Identifier(p.Name, language), typeName(p.Type, language), p.Type)
	}
	return strings.Join(parts, ", ")
}

func pythonParams(list []Param) string {
	s := params(list, "python", func(name, typ string, _ Type) string { return name + ": " + typ })
	if s != "" {
		return "self, " + s
	}
	return "self"
}

func pythonStarter(sig Signature) string {
	method := func(m Method) string {
		return fmt.Sprintf("    def %s(%s) -> %s:\n        \n", Identifier(m.Name, "python"), pythonParams(m.Params), pythonType(m.Returns))
	}
	if sig.Kind == "function" {
		return "class Solution:\n" + method(Method{Name: sig.Name, Params: sig.Params, Returns: sig.Returns})
	}
	parts := []string{fmt.Sprintf("    def __init__(%s):\n        \n", pythonParams(sig.Constructor))}
	for _, m := range sig.Methods {
		parts = append(parts, method(m))
	}
	return "class " + sig.Name + ":\n" + strings.Join(parts, "\n")
}

func javaStarter(sig Signature) string {
	list := func(ps []Param) string {
		return params(ps, "java", func(name, typ string, _ Type) string { return typ + " " + name })
	}
	method := func(m Method) string {
		return fmt.Sprintf("    public %s %s(%s) {\n        \n    }\n", javaType(m.Returns), Identifier(m.Name, "java"), list(m.Params))
	}
	if sig.Kind == "function" {
		return "class Solution {\n" + method(Method{Name: sig.Name, Params: sig.Params, Returns: sig.Returns}) + "}\n"
	}
	parts := []string{fmt.Sprintf("    public %s(%s) {\n        \n    }\n", sig.Name, list(sig.Constructor))}
	for _, m := range sig.Methods {
		parts = append(parts, method(m))
	}
	return "class " + sig.Name + " {\n" + strings.Join(parts, "\n") + "}\n"
}

func cppStarter(sig Signature) string {
	list := func(ps []Param) string {
		return params(ps, "cpp", func(name, typ string, t Type) string {
			switch t.Kind {
			case KindList, KindMap, KindGraph:
				return typ + "& " + name
			case KindString:
				return "const " + typ + "& " + name
			default:
				return typ + " " + name
			}
		})
	}
	method := func(m Method) string {
		return fmt.Sprintf("    %s %s(%s) {\n        \n    }\n", cppType(m.Returns), Identifier(m.Name, "cpp"), list(m.Params))
	}
	if sig.Kind == "function" {
		return "class Solution {\npublic:\n" + method(Method{Name: sig.Name, Params: sig.Params, Returns: sig.Returns}) + "};\n"
	}
	parts := []string{fmt.Sprintf("    %s(%s) {\n        \n    }\n", sig.Name, list(sig.Constructor))}
	for _, m := range sig.Methods {
		parts = append(parts, method(m))
	}
	return "class " + sig.Name + " {\npublic:\n" + strings.Join(parts, "\n") + "};\n"
}

func scriptStarter(sig Signature, language string) string {
	typed := language == "typescript"
	list := func(ps []Param) string {
		return params(ps, language, func(name, typ string, _ Type) string {
			if typed {
				return name + ": " + typ
			}
			return name
		})
	}
	doc := func(m Method, indent string, returns bool) string {
		if typed || (len(m.Params) == 0 && !returns) {
			return ""
		}
		var b strings.Builder
		b.WriteString(indent + "/**\n")
		for _, p := range m.Params {
			fmt.Fprintf(&b, "%s * @param {%s} %s\n", indent, scriptType(p.Type), Identifier(p.Name, language))
		}
		if returns {
			fmt.Fprintf(&b, "%s * @returns {%s}\n", indent, scriptType(m.Returns))
		}
		b.WriteString(indent + " */\n")
		return b.String()
	}
	result := func(t Type) string {
		if typed {
			return ": " + scriptType(t)
		}
		return ""
	}
	if sig.Kind == "function" {
		m := Method{Name: sig.Name, Params: sig.Params, Returns: sig.Returns}
		return fmt.Sprintf("%sexport function %s(%s)%s {\n  \n}\n", doc(m, "", true), Identifier(sig.Name, language), list(sig.Params), result(sig.Returns))
	}
	constructor := Method{Params: sig.Constructor}
	parts := []string{fmt.Sprintf("%s  constructor(%s) {\n    \n  }\n", doc(constructor, "  ", false), list(sig.Constructor))}
	for _, m := range sig.Methods {
		parts = append(parts, fmt.Sprintf("%s  %s(%s)%s {\n    \n  }\n", doc(m, "  ", true), m.Name, list(m.Params), result(m.Returns)))
	}
	return "export class " + sig.Name + " {\n" + strings.Join(parts, "\n") + "}\n"
}
