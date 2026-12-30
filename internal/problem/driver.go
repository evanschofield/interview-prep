package problem

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

//go:embed drivers
var driverFS embed.FS

// Driver returns the program that reads encoded inputs, calls the user's code and writes encoded outputs.
// Its contract with the runner is in docs/reference/driver-protocol.md.
func Driver(sig Signature, language string) (string, error) {
	if err := checkSignature(sig); err != nil {
		return "", err
	}
	switch language {
	case "python":
		return pythonDriver(sig)
	case "java":
		return javaDriver(sig)
	case "cpp":
		return cppDriver(sig)
	case "javascript", "typescript":
		return scriptDriver(sig, language == "typescript")
	default:
		return "", fmt.Errorf("unknown language %q", language)
	}
}

// EncodeInput encodes the input of one test: the arguments of a function, or the call sequence of a class.
func EncodeInput(sig Signature, t Test) (string, error) {
	if sig.Kind != "class" {
		args := t.Args
		if t.Generator != nil {
			var err error
			if args, err = Generate(*t.Generator); err != nil {
				return "", err
			}
		}
		return EncodeArgs(sig.Params, args)
	}
	var parts []string
	add := func(s string) {
		// A method without parameters encodes to nothing, which must not leave a double separator.
		if s != "" {
			parts = append(parts, s)
		}
	}
	head, err := EncodeArgs(sig.Constructor, t.ConstructorArgs)
	if err != nil {
		return "", fmt.Errorf("constructor: %w", err)
	}
	add(head)
	add(fmt.Sprint(len(t.Calls)))
	for i, c := range t.Calls {
		index := methodIndex(sig, c.Method)
		if index < 0 {
			return "", fmt.Errorf("call %d: unknown method %q", i, c.Method)
		}
		args, err := EncodeArgs(sig.Methods[index].Params, c.Args)
		if err != nil {
			return "", fmt.Errorf("call %d: %s: %w", i, c.Method, err)
		}
		add(fmt.Sprint(index))
		add(args)
	}
	return strings.Join(parts, " "), nil
}

func methodIndex(sig Signature, name string) int {
	for i, m := range sig.Methods {
		if m.Name == name {
			return i
		}
	}
	return -1
}

// runtime returns an embedded driver runtime with its placeholder lines replaced.
func runtime(name string, replacements ...string) (string, error) {
	data, err := driverFS.ReadFile("drivers/" + name)
	if err != nil {
		return "", err
	}
	text := string(data)
	for i := 0; i+1 < len(replacements); i += 2 {
		if !strings.Contains(text, replacements[i]) {
			return "", errors.New("driver runtime has no " + replacements[i])
		}
		text = strings.Replace(text, replacements[i], replacements[i+1], 1)
	}
	return text, nil
}

// pick returns the text for each node class that the signature uses. Unused classes stay undefined,
// so that the user can define their own class with the same name.
func pick(sig Signature, list, tree string) string {
	var out string
	if uses(sig, KindLinkedList) {
		out += list
	}
	if uses(sig, KindBinaryTree) {
		out += tree
	}
	return out
}

// table renders a type as nested arrays for the Python and JavaScript runtimes, which share the notation.
func table(t Type) string {
	var parts []string
	for _, inner := range []*Type{t.Of, t.Key, t.Value} {
		if inner != nil {
			parts = append(parts, ", "+table(*inner))
		}
	}
	return fmt.Sprintf("[%q%s]", t.Kind, strings.Join(parts, ""))
}

func tables(list []Param) string {
	parts := make([]string, len(list))
	for i, p := range list {
		parts[i] = table(p.Type)
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

// runCall renders the call to runFunction or runClass for the Python and JavaScript runtimes.
func runCall(sig Signature, language, function, class, none string) string {
	if sig.Kind == "function" {
		return fmt.Sprintf("%s(%q, %s, %s)", function, Identifier(sig.Name, language), tables(sig.Params), table(sig.Returns))
	}
	methods := make([]string, len(sig.Methods))
	for i, m := range sig.Methods {
		returns := none
		if m.Returns.Kind != KindVoid {
			returns = table(m.Returns)
		}
		name := m.Name
		if language == "python" {
			name = Identifier(name, language)
		}
		methods[i] = fmt.Sprintf("[%q, %s, %s]", name, tables(m.Params), returns)
	}
	return fmt.Sprintf("%s(%q, %s, [%s])", class, sig.Name, tables(sig.Constructor), strings.Join(methods, ", "))
}

func pythonDriver(sig Signature) (string, error) {
	nodes := pick(sig, `

class ListNode:
    def __init__(self, val=0, next=None):
        self.val = val
        self.next = next
`, `

class TreeNode:
    def __init__(self, val=0, left=None, right=None):
        self.val = val
        self.left = left
        self.right = right
`)
	exports := pick(sig, "    module.ListNode = ListNode\n", "    module.TreeNode = TreeNode\n")
	text, err := runtime("runtime.py", "#NODES#\n", nodes+"\n", "#EXPORTS#\n", exports)
	if err != nil {
		return "", err
	}
	hasStrings := "False"
	if uses(sig, KindString) {
		hasStrings = "True"
	}
	return text + fmt.Sprintf("_HAS_STRINGS = %s\n_run = %s\n_main()\n", hasStrings, runCall(sig, "python", "_run_function", "_run_class", "None")), nil
}

func scriptDriver(sig Signature, typed bool) (string, error) {
	text, err := runtime("runtime.ts")
	if err != nil {
		return "", err
	}
	text += "const Nodes: any = {\n" + pick(sig, `  ListNode: class ListNode {
    val: any;
    next: any;
    constructor(val: any = 0, next: any = null) {
      this.val = val;
      this.next = next;
    }
  },
`, `  TreeNode: class TreeNode {
    val: any;
    left: any;
    right: any;
    constructor(val: any = 0, left: any = null, right: any = null) {
      this.val = val;
      this.left = left;
      this.right = right;
    }
  },
`) + "};\nObject.assign(globalThis, Nodes);\n"
	if typed {
		if declarations := pick(sig, `  class ListNode {
    val: number;
    next: ListNode | null;
    constructor(val?: number, next?: ListNode | null);
  }
`, `  class TreeNode {
    val: number;
    left: TreeNode | null;
    right: TreeNode | null;
    constructor(val?: number, left?: TreeNode | null, right?: TreeNode | null);
  }
`); declarations != "" {
			text += "declare global {\n" + declarations + "}\n"
		}
		// This assignment makes tsc compare the user's signature with the expected one.
		text += fmt.Sprintf("export const check: %s = null as unknown as (typeof import(\"./solution.js\"))[%q];\n", scriptSignature(sig), Identifier(sig.Name, "typescript"))
	} else {
		text = strings.NewReplacer(": any", "", ": Promise<any>", "").Replace(text)
	}
	return text + fmt.Sprintf("await main(() => import(\"./solution.js\"), %s);\n", runCall(sig, "javascript", "runFunction", "runClass", "null")), nil
}

// scriptSignature renders the TypeScript type that the user's export must be assignable to.
func scriptSignature(sig Signature) string {
	list := func(ps []Param) string {
		return params(ps, "typescript", func(name, typ string, _ Type) string { return name + ": " + typ })
	}
	if sig.Kind == "function" {
		return fmt.Sprintf("(%s) => %s", list(sig.Params), scriptType(sig.Returns))
	}
	methods := make([]string, len(sig.Methods))
	for i, m := range sig.Methods {
		methods[i] = fmt.Sprintf("%s(%s): %s", m.Name, list(m.Params), scriptType(m.Returns))
	}
	return fmt.Sprintf("new (%s) => { %s }", list(sig.Constructor), strings.Join(methods, "; "))
}

func javaDescriptor(t Type) string {
	switch t.Kind {
	case KindList, KindNullable:
		return fmt.Sprintf("new T(%q, %s, null)", t.Kind, javaDescriptor(*t.Of))
	case KindMap:
		return fmt.Sprintf("new T(%q, %s, %s)", t.Kind, javaDescriptor(*t.Key), javaDescriptor(*t.Value))
	default:
		return fmt.Sprintf("new T(%q)", t.Kind)
	}
}

func javaDriver(sig Signature) (string, error) {
	nodes := pick(sig, `class ListNode {
    int val;
    ListNode next;
    ListNode() {}
    ListNode(int val) { this.val = val; }
    ListNode(int val, ListNode next) { this.val = val; this.next = next; }
}

`, `class TreeNode {
    int val;
    TreeNode left;
    TreeNode right;
    TreeNode() {}
    TreeNode(int val) { this.val = val; }
    TreeNode(int val, TreeNode left, TreeNode right) { this.val = val; this.left = left; this.right = right; }
}

`)
	decode := pick(sig, `            case "linked_list": {
                ListNode head = new ListNode();
                ListNode tail = head;
                for (int n = r.count(); n > 0; n--) tail = tail.next = new ListNode((int) r.integer());
                return head.next;
            }
`, `            case "binary_tree": {
                Object[] values = ((List<?>) decodeList(NULLABLE_INTS.of, r)).toArray();
                if (values.length == 0) return null;
                TreeNode root = new TreeNode((Integer) values[0]);
                List<TreeNode> level = new ArrayList<>(List.of(root));
                for (int i = 1, k = 0; i < values.length; k++) {
                    TreeNode node = level.get(k);
                    if (values[i] != null) level.add(node.left = new TreeNode((Integer) values[i]));
                    if (++i < values.length && values[i] != null) level.add(node.right = new TreeNode((Integer) values[i]));
                    i++;
                }
                return root;
            }
`)
	encode := pick(sig, `            case "linked_list" -> {
                List<Integer> items = new ArrayList<>();
                for (ListNode node = (ListNode) v; node != null; node = node.next) {
                    if (items.size() >= MAX_NODES) throw new Mismatch("The returned linked list has a cycle or is too long.");
                    items.add(node.val);
                }
                encodeList(INTS, INT, items, out);
            }
`, `            case "binary_tree" -> {
                List<TreeNode> level = new ArrayList<>();
                List<Integer> values = new ArrayList<>();
                level.add((TreeNode) v);
                for (int i = 0; i < level.size(); i++) {
                    TreeNode node = level.get(i);
                    values.add(node == null ? null : node.val);
                    if (node == null) continue;
                    if (level.size() > 2 * MAX_NODES) throw new Mismatch("The returned tree has a cycle or is too large.");
                    level.add(node.left);
                    level.add(node.right);
                }
                while (!values.isEmpty() && values.getLast() == null) values.removeLast();
                encodeList(NULLABLE_INTS, NULLABLE_INTS.of, values, out);
            }
`)
	text, err := runtime("Runtime.java", "//NODES//\n", nodes, "//DECODE_NODES//\n", decode, "//ENCODE_NODES//\n", encode)
	if err != nil {
		return "", err
	}
	var fields, body strings.Builder
	arguments := func(prefix string, list []Param, indent string) string {
		names := make([]string, len(list))
		for i, p := range list {
			names[i] = fmt.Sprintf("%s%d", prefix, i)
			field := strings.ToUpper(names[i])
			fmt.Fprintf(&fields, "    static final T %s = %s;\n", field, javaDescriptor(p.Type))
			fmt.Fprintf(&body, "%s%s %s = (%s) decode(%s, r);\n", indent, javaType(p.Type), names[i], javaType(p.Type), field)
		}
		return strings.Join(names, ", ")
	}
	call := func(target string, m Method, field, args, indent string) {
		expression := fmt.Sprintf("%s.%s(%s)", target, Identifier(m.Name, "java"), args)
		if m.Returns.Kind == KindVoid {
			fmt.Fprintf(&body, "%sstart = System.nanoTime();\n%s%s;\n%sspent += System.nanoTime() - start;\n", indent, indent, expression, indent)
			return
		}
		fmt.Fprintf(&fields, "    static final T %s = %s;\n", field, javaDescriptor(m.Returns))
		fmt.Fprintf(&body, "%sstart = System.nanoTime();\n%svar value = %s;\n%sspent += System.nanoTime() - start;\n%sencode(%s, value, out);\n", indent, indent, expression, indent, indent, field)
	}
	body.WriteString("        long start;\n")
	if sig.Kind == "function" {
		args := arguments("a", sig.Params, "        ")
		body.WriteString("        Solution target = new Solution();\n")
		call("target", Method{Name: sig.Name, Returns: sig.Returns}, "RETURNS", args, "        ")
	} else {
		args := arguments("a", sig.Constructor, "        ")
		fmt.Fprintf(&body, "        start = System.nanoTime();\n        %s target = new %s(%s);\n        spent += System.nanoTime() - start;\n", sig.Name, sig.Name, args)
		body.WriteString("        for (int n = r.count(); n > 0; n--) {\n            switch (r.count()) {\n")
		for i, m := range sig.Methods {
			fmt.Fprintf(&body, "                case %d -> {\n", i)
			args := arguments(fmt.Sprintf("m%da", i), m.Params, "                    ")
			call("target", m, fmt.Sprintf("M%dRETURNS", i), args, "                    ")
			body.WriteString("                }\n")
		}
		body.WriteString("                default -> throw new IllegalStateException();\n            }\n        }\n")
	}
	return text + fields.String() + "\n    @SuppressWarnings(\"unchecked\")\n    static void run(Reader r, StringBuilder out) throws Throwable {\n" + body.String() + "    }\n}\n", nil
}

func cppDriver(sig Signature) (string, error) {
	nodes := pick(sig, `
struct ListNode {
    int val;
    ListNode* next;
    ListNode(int val = 0, ListNode* next = nullptr) : val(val), next(next) {}
};
`, `
struct TreeNode {
    int val;
    TreeNode* left;
    TreeNode* right;
    TreeNode(int val = 0, TreeNode* left = nullptr, TreeNode* right = nullptr) : val(val), left(left), right(right) {}
};
`)
	write := pick(sig, `template <> struct Codec<ListNode*> {
    static ListNode* read(Reader& r) {
        ListNode head;
        ListNode* tail = &head;
        for (long long n = r.integer(); n > 0; n--) tail = tail->next = new ListNode(static_cast<int>(r.integer()));
        return head.next;
    }
};
inline void write(Out& out, const ListNode* node) {
    std::size_t count = 0;
    Out items;
    for (; node; node = node->next) {
        if (++count > maxNodes) throw Mismatch("The returned linked list has a cycle or is too long.");
        write(items, node->val);
    }
    write(out, count);
    out += items;
}
`, `template <> struct Codec<TreeNode*> {
    static TreeNode* read(Reader& r) {
        auto values = Codec<std::vector<std::optional<int>>>::read(r);
        if (values.empty()) return nullptr;
        std::vector<TreeNode*> level{new TreeNode(*values[0])};
        for (std::size_t i = 1, k = 0; i < values.size(); k++) {
            if (values[i]) level.push_back(level[k]->left = new TreeNode(*values[i]));
            if (++i < values.size() && values[i]) level.push_back(level[k]->right = new TreeNode(*values[i]));
            i++;
        }
        return level[0];
    }
};
inline void write(Out& out, const TreeNode* root) {
    std::vector<const TreeNode*> level{root};
    std::size_t last = 0;
    for (std::size_t i = 0; i < level.size(); i++) {
        if (!level[i]) continue;
        if (level.size() > 2 * maxNodes) throw Mismatch("The returned tree has a cycle or is too large.");
        last = i + 1;
        const TreeNode* node = level[i];
        level.push_back(node->left);
        level.push_back(node->right);
    }
    write(out, last);
    for (std::size_t i = 0; i < last; i++) {
        write(out, level[i] != nullptr);
        if (level[i]) write(out, level[i]->val);
    }
}
`)
	text, err := runtime("runtime.hpp", "//NODES//\n", nodes, "//WRITE_NODES//\n", write)
	if err != nil {
		return "", err
	}
	var body strings.Builder
	arguments := func(list []Param, indent string) string {
		names := make([]string, len(list))
		for i, p := range list {
			names[i] = fmt.Sprintf("a%d", i)
			fmt.Fprintf(&body, "%sauto %s = driver__::Codec<%s>::read(r);\n", indent, names[i], cppType(p.Type))
		}
		return strings.Join(names, ", ")
	}
	call := func(target string, m Method, args, indent string) {
		expression := fmt.Sprintf("%s.%s(%s)", target, Identifier(m.Name, "cpp"), args)
		if m.Returns.Kind == KindVoid {
			fmt.Fprintf(&body, "%s{\n%s    driver__::Timer timer;\n%s    %s;\n%s}\n", indent, indent, indent, expression, indent)
			return
		}
		fmt.Fprintf(&body, "%sauto call = [&]() -> decltype(auto) {\n%s    driver__::Timer timer;\n%s    return %s;\n%s};\n", indent, indent, indent, expression, indent)
		fmt.Fprintf(&body, "%sdriver__::result<%s>(out, call());\n", indent, cppType(m.Returns))
	}
	if sig.Kind == "function" {
		args := arguments(sig.Params, "        ")
		body.WriteString("        Solution target;\n")
		call("target", Method{Name: sig.Name, Returns: sig.Returns}, args, "        ")
	} else {
		args := arguments(sig.Constructor, "        ")
		fmt.Fprintf(&body, "        auto make = [&] {\n            driver__::Timer timer;\n            return std::unique_ptr<%s>(new %s(%s));\n        };\n        auto target = make();\n", sig.Name, sig.Name, args)
		body.WriteString("        for (long long n = r.integer(); n > 0; n--) {\n            switch (r.integer()) {\n")
		for i, m := range sig.Methods {
			fmt.Fprintf(&body, "                case %d: {\n", i)
			args := arguments(m.Params, "                    ")
			call("(*target)", m, args, "                    ")
			body.WriteString("                    break;\n                }\n")
		}
		body.WriteString("            }\n        }\n")
	}
	// A solution may redefine int as a macro, which would otherwise break main.
	// Optimizing the driver itself would double the time it takes to compile. The user's code isn't affected.
	const slow = "#pragma GCC push_options\n#pragma GCC optimize(\"O0\")\n"
	text = strings.Replace(text, "namespace driver__ {\n", slow+"namespace driver__ {\n", 1) + "#pragma GCC pop_options\n\n"
	return text + "#include \"solution.cpp\"\n#undef int\n\nint main() {\n    return driver__::loop([](driver__::Reader& r, driver__::Out& out) {\n        (void)r;\n" + body.String() + "    });\n}\n", nil
}

// jsonString is used for display of strings, without the HTML escaping of json.Marshal.
func jsonString(s string) string {
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(s); err != nil {
		return fmt.Sprintf("%q", s)
	}
	return strings.TrimSuffix(b.String(), "\n")
}
