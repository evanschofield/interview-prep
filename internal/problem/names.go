package problem

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
)

// Languages lists the languages that a user can write solutions in, in display order.
var Languages = []string{"python", "java", "cpp", "javascript", "typescript"}

// reserved holds the keywords that a camelCase identifier can collide with. Such a name gets a trailing underscore.
var reserved = map[string][]string{
	"python": strings.Fields("and as assert async await break class continue def del elif else except finally for from global if import in is lambda nonlocal not or pass raise return try while with yield self"),
	"java": strings.Fields("abstract assert boolean break byte case catch char class const continue default do double else enum extends final finally float for goto if implements import instanceof int interface long native new package private protected public return short static strictfp super switch synchronized this throw throws transient try void volatile while true false null " +
		"notify wait getClass hashCode"),
	"cpp":        strings.Fields("alignas alignof and asm auto bitand bitor bool break case catch char class compl concept const consteval constexpr constinit continue decltype default delete do double else enum explicit export extern false float for friend goto if inline int long mutable namespace new noexcept not nullptr operator or private protected public register requires return short signed sizeof static struct switch template this throw true try typedef typeid typename union unsigned using virtual void volatile while xor"),
	"javascript": strings.Fields("arguments await break case catch class const continue debugger default delete do else enum eval export extends false finally for function if implements import in instanceof interface let new null package private protected public return static super switch this throw true try typeof undefined var void while with yield"),
}

// Identifier converts a camelCase name from a signature to the name used in a language's code.
func Identifier(name, language string) string {
	switch language {
	case "python":
		name = snakeCase(name)
	case "typescript":
		language = "javascript"
	}
	if slices.Contains(reserved[language], name) {
		return name + "_"
	}
	return name
}

// snakeCase converts camelCase and keeps runs of capitals together, so parseURL becomes parse_url.
func snakeCase(name string) string {
	var b strings.Builder
	runes := []rune(name)
	for i, r := range runes {
		if unicode.IsUpper(r) && i > 0 {
			nextLower := i+1 < len(runes) && unicode.IsLower(runes[i+1])
			if !unicode.IsUpper(runes[i-1]) || nextLower {
				b.WriteByte('_')
			}
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}

// TypeLabel names a type for display independently of any language, as in list<int>.
func TypeLabel(t Type) string {
	switch t.Kind {
	case KindList, KindNullable:
		return fmt.Sprintf("%s<%s>", t.Kind, TypeLabel(*t.Of))
	case KindMap:
		return fmt.Sprintf("map<%s, %s>", TypeLabel(*t.Key), TypeLabel(*t.Value))
	case KindLinkedList:
		return "linked list"
	case KindBinaryTree:
		return "binary tree"
	default:
		return string(t.Kind)
	}
}

// typeName returns the type in a language, following the mapping table in the driver protocol.
func typeName(t Type, language string) string {
	switch language {
	case "python":
		return pythonType(t)
	case "java":
		return javaType(t)
	case "cpp":
		return cppType(t)
	default:
		return scriptType(t)
	}
}

func pythonType(t Type) string {
	switch t.Kind {
	case KindInt, KindLong:
		return "int"
	case KindString:
		return "str"
	case KindList:
		return "list[" + pythonType(*t.Of) + "]"
	case KindMap:
		return "dict[" + pythonType(*t.Key) + ", " + pythonType(*t.Value) + "]"
	case KindNullable:
		return strings.TrimSuffix(pythonType(*t.Of), " | None") + " | None"
	case KindLinkedList:
		return "ListNode | None"
	case KindBinaryTree:
		return "TreeNode | None"
	case KindGraph:
		return "list[list[int]]"
	case KindVoid:
		return "None"
	default:
		return string(t.Kind)
	}
}

func javaType(t Type) string {
	switch t.Kind {
	case KindFloat:
		return "double"
	case KindBool:
		return "boolean"
	case KindString:
		return "String"
	case KindList:
		switch t.Of.Kind {
		case KindInt, KindLong, KindFloat, KindBool:
			return javaType(*t.Of) + "[]"
		case KindList:
			if t.Of.Of.Kind == KindInt {
				return "int[][]"
			}
		}
		return "List<" + javaBoxed(*t.Of) + ">"
	case KindMap:
		return "Map<" + javaBoxed(*t.Key) + ", " + javaBoxed(*t.Value) + ">"
	case KindNullable:
		return javaBoxed(*t.Of)
	case KindLinkedList:
		return "ListNode"
	case KindBinaryTree:
		return "TreeNode"
	case KindGraph:
		return "int[][]"
	default:
		return string(t.Kind)
	}
}

func javaBoxed(t Type) string {
	switch t.Kind {
	case KindInt:
		return "Integer"
	case KindLong:
		return "Long"
	case KindFloat:
		return "Double"
	case KindBool:
		return "Boolean"
	default:
		return javaType(t)
	}
}

func cppType(t Type) string {
	switch t.Kind {
	case KindLong:
		return "long long"
	case KindFloat:
		return "double"
	case KindString:
		return "std::string"
	case KindList:
		return "std::vector<" + cppType(*t.Of) + ">"
	case KindMap:
		return "std::unordered_map<" + cppType(*t.Key) + ", " + cppType(*t.Value) + ">"
	case KindNullable:
		return "std::optional<" + cppType(*t.Of) + ">"
	case KindLinkedList:
		return "ListNode*"
	case KindBinaryTree:
		return "TreeNode*"
	case KindGraph:
		return "std::vector<std::vector<int>>"
	default:
		return string(t.Kind)
	}
}

func scriptType(t Type) string {
	switch t.Kind {
	case KindInt, KindFloat:
		return "number"
	case KindLong:
		return "bigint"
	case KindBool:
		return "boolean"
	case KindList:
		inner := scriptType(*t.Of)
		if strings.Contains(inner, " | ") && !strings.HasSuffix(inner, ">") {
			inner = "(" + inner + ")"
		}
		return inner + "[]"
	case KindMap:
		return "Map<" + scriptType(*t.Key) + ", " + scriptType(*t.Value) + ">"
	case KindNullable:
		return strings.TrimSuffix(scriptType(*t.Of), " | null") + " | null"
	case KindLinkedList:
		return "ListNode | null"
	case KindBinaryTree:
		return "TreeNode | null"
	case KindGraph:
		return "number[][]"
	default:
		return string(t.Kind)
	}
}

// uses reports whether any type in the signature contains the kind.
func uses(s Signature, kind Kind) bool {
	found := false
	visit := func(t Type) {
		for _, x := range flatten(t) {
			found = found || x.Kind == kind
		}
	}
	for _, p := range slices.Concat(s.Params, s.Constructor) {
		visit(p.Type)
	}
	visit(s.Returns)
	for _, m := range s.Methods {
		visit(m.Returns)
		for _, p := range m.Params {
			visit(p.Type)
		}
	}
	return found
}

func flatten(t Type) []Type {
	out := []Type{t}
	for _, inner := range []*Type{t.Of, t.Key, t.Value} {
		if inner != nil {
			out = append(out, flatten(*inner)...)
		}
	}
	return out
}
