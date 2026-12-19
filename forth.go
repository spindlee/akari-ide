package main

import (
	"bufio"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// AKARI ships a small Forth interpreter so Forth programs run even when gforth
// is not installed. It implements the core word set: arithmetic, stack
// manipulation, comparisons, memory, colon definitions, IF/ELSE/THEN,
// BEGIN/UNTIL/WHILE/REPEAT, DO/LOOP, variables and constants.

type forthError string

const forthStringBase = int64(1) << 40

type forthToken struct {
	text string
	kind byte // 0 = word, 1 = ." print string, 2 = s" string literal
}

type forthOp struct {
	kind   byte // c call, l literal, p print string, s string literal, b branch, z zero-branch, x exit, o loop
	word   *forthWord
	number int64
	target int
	text   string
}

type forthWord struct {
	name      string
	ops       []forthOp
	primitive func(*forthVM)
	immediate bool
}

type forthVM struct {
	stack      []int64
	rstack     []int64
	memory     map[int64]int64
	here       int64
	strings    []string
	words      map[string]*forthWord
	current    *forthWord
	last       *forthWord
	compiling  bool
	out        io.Writer
	in         *bufio.Reader
	base       int64
	quit       bool
	ifStack    []int
	beginStack []int
	whileStack []int
	loopStack  []int
}

func runForth(source string, input io.Reader, output io.Writer) (err error) {
	vm := newForthVM(input, output)
	defer func() {
		if recovered := recover(); recovered != nil {
			if forthFailure, ok := recovered.(forthError); ok {
				err = fmt.Errorf("%s", string(forthFailure))
				return
			}
			panic(recovered)
		}
	}()

	tokens := forthTokens(source)
	for index := 0; index < len(tokens); index++ {
		token := tokens[index]
		switch token.kind {
		case 1:
			if vm.compiling {
				vm.current.ops = append(vm.current.ops, forthOp{kind: 'p', text: token.text})
			} else {
				vm.writeString(token.text)
			}
			continue
		case 2:
			if vm.compiling {
				vm.current.ops = append(vm.current.ops, forthOp{kind: 's', text: token.text})
			} else {
				vm.pushString(token.text)
			}
			continue
		}

		name := token.text
		switch name {
		case ":":
			index++
			if index >= len(tokens) {
				vm.fail("':' without a name")
			}
			vm.startDefinition(tokens[index].text)
			continue
		case ";":
			vm.endDefinition()
			continue
		case "immediate":
			if vm.last != nil {
				vm.last.immediate = true
			}
			continue
		case "variable":
			index++
			if index >= len(tokens) {
				vm.fail("variable without a name")
			}
			vm.defineVariable(tokens[index].text)
			continue
		case "constant":
			index++
			if index >= len(tokens) {
				vm.fail("constant without a name")
			}
			vm.defineConstant(tokens[index].text)
			continue
		case "char":
			index++
			if index >= len(tokens) {
				vm.fail("char without a character")
			}
			runes := []rune(tokens[index].text)
			if len(runes) == 0 {
				vm.fail("char needs a non-empty token")
			}
			vm.push(int64(runes[0]))
			continue
		}

		if number, ok := vm.parseNumber(name); ok {
			if vm.compiling {
				vm.current.ops = append(vm.current.ops, forthOp{kind: 'l', number: number})
			} else {
				vm.push(number)
			}
			continue
		}

		word, ok := vm.words[name]
		if !ok {
			vm.fail("unknown word %q", name)
		}
		if vm.compiling && !word.immediate {
			vm.current.ops = append(vm.current.ops, forthOp{kind: 'c', word: word})
			continue
		}
		vm.execute(word)
		if vm.quit {
			return nil
		}
	}
	return nil
}

func forthTokens(source string) []forthToken {
	runes := []rune(source)
	tokens := make([]forthToken, 0, len(runes)/3)
	for index := 0; index < len(runes); {
		current := runes[index]
		switch {
		case unicode.IsSpace(current):
			index++
		case current == '\\':
			for index < len(runes) && runes[index] != '\n' {
				index++
			}
		case current == '(':
			index++
			for index < len(runes) && runes[index] != ')' {
				index++
			}
			if index < len(runes) {
				index++
			}
		case current == '.' && index+1 < len(runes) && runes[index+1] == '"':
			index += 2
			if index < len(runes) && unicode.IsSpace(runes[index]) {
				index++
			}
			var text strings.Builder
			for index < len(runes) && runes[index] != '"' {
				text.WriteRune(runes[index])
				index++
			}
			if index < len(runes) {
				index++
			}
			tokens = append(tokens, forthToken{text: text.String(), kind: 1})
		case current == 's' && index+1 < len(runes) && runes[index+1] == '"':
			index += 2
			if index < len(runes) && unicode.IsSpace(runes[index]) {
				index++
			}
			var text strings.Builder
			for index < len(runes) && runes[index] != '"' {
				text.WriteRune(runes[index])
				index++
			}
			if index < len(runes) {
				index++
			}
			tokens = append(tokens, forthToken{text: text.String(), kind: 2})
		default:
			start := index
			for index < len(runes) && !unicode.IsSpace(runes[index]) {
				index++
			}
			tokens = append(tokens, forthToken{text: string(runes[start:index])})
		}
	}
	return tokens
}

func newForthVM(input io.Reader, output io.Writer) *forthVM {
	vm := &forthVM{
		memory: map[int64]int64{},
		here:   4096,
		words:  map[string]*forthWord{},
		out:    output,
		in:     bufio.NewReader(input),
		base:   10,
	}
	vm.registerCore()
	return vm
}

func (vm *forthVM) fail(format string, args ...interface{}) {
	panic(forthError(fmt.Sprintf(format, args...)))
}

func (vm *forthVM) push(value int64) {
	vm.stack = append(vm.stack, value)
}

func (vm *forthVM) pop() int64 {
	if len(vm.stack) == 0 {
		vm.fail("stack underflow")
	}
	value := vm.stack[len(vm.stack)-1]
	vm.stack = vm.stack[:len(vm.stack)-1]
	return value
}

func (vm *forthVM) pop2() (int64, int64) {
	second := vm.pop()
	first := vm.pop()
	return first, second
}

func (vm *forthVM) writeString(text string) {
	if _, err := io.WriteString(vm.out, text); err != nil {
		vm.fail("write: %v", err)
	}
}

func (vm *forthVM) pushString(text string) {
	vm.strings = append(vm.strings, text)
	vm.push(forthStringBase + int64(len(vm.strings)))
	vm.push(int64(len(text)))
}

func (vm *forthVM) parseNumber(token string) (int64, bool) {
	if token == "" {
		return 0, false
	}
	text := token
	negative := strings.HasPrefix(text, "-")
	if negative {
		text = text[1:]
	}
	if text == "" {
		return 0, false
	}
	value, err := strconv.ParseInt(text, int(vm.base), 64)
	if err != nil {
		return 0, false
	}
	if negative {
		value = -value
	}
	return value, true
}

func (vm *forthVM) startDefinition(name string) {
	if vm.compiling {
		vm.fail("nested ':' definition")
	}
	word := &forthWord{name: name}
	vm.words[name] = word
	vm.current = word
	vm.compiling = true
	vm.ifStack = vm.ifStack[:0]
	vm.beginStack = vm.beginStack[:0]
	vm.whileStack = vm.whileStack[:0]
	vm.loopStack = vm.loopStack[:0]
}

func (vm *forthVM) endDefinition() {
	if !vm.compiling {
		vm.fail("';' outside a definition")
	}
	vm.compiling = false
	vm.last = vm.current
	vm.current = nil
}

func (vm *forthVM) defineVariable(name string) {
	address := vm.here
	vm.here += 8
	vm.words[name] = &forthWord{name: name, primitive: func(v *forthVM) {
		v.push(address)
	}}
	vm.last = vm.words[name]
}

func (vm *forthVM) defineConstant(name string) {
	value := vm.pop()
	vm.words[name] = &forthWord{name: name, primitive: func(v *forthVM) {
		v.push(value)
	}}
	vm.last = vm.words[name]
}

func (vm *forthVM) requireCompiling(name string) {
	if !vm.compiling {
		vm.fail("%s is compile-only", name)
	}
}

func (vm *forthVM) compileCall(name string) {
	word, ok := vm.words[name]
	if !ok {
		vm.fail("missing word %q", name)
	}
	vm.current.ops = append(vm.current.ops, forthOp{kind: 'c', word: word})
}

func (vm *forthVM) execute(word *forthWord) {
	if word.primitive != nil {
		word.primitive(vm)
		return
	}
	pc := 0
	for pc < len(word.ops) {
		if vm.quit {
			return
		}
		op := word.ops[pc]
		switch op.kind {
		case 'c':
			vm.execute(op.word)
		case 'l':
			vm.push(op.number)
		case 'p':
			vm.writeString(op.text)
		case 's':
			vm.pushString(op.text)
		case 'b':
			pc = op.target
			continue
		case 'z':
			if vm.pop() == 0 {
				pc = op.target
				continue
			}
		case 'x':
			return
		case 'o':
			if len(vm.rstack) < 2 {
				vm.fail("loop: return stack underflow")
			}
			index := vm.rstack[len(vm.rstack)-1] + 1
			limit := vm.rstack[len(vm.rstack)-2]
			if index < limit {
				vm.rstack[len(vm.rstack)-1] = index
				pc = op.target
				continue
			}
			vm.rstack = vm.rstack[:len(vm.rstack)-2]
		}
		pc++
	}
}

func (vm *forthVM) def(name string, primitive func(*forthVM)) {
	vm.words[name] = &forthWord{name: name, primitive: primitive}
}

func (vm *forthVM) defImmediate(name string, primitive func(*forthVM)) {
	vm.words[name] = &forthWord{name: name, primitive: primitive, immediate: true}
}

func (vm *forthVM) registerCore() {
	// Stack manipulation
	vm.def("dup", func(v *forthVM) { value := v.pop(); v.push(value); v.push(value) })
	vm.def("drop", func(v *forthVM) { v.pop() })
	vm.def("swap", func(v *forthVM) { a, b := v.pop2(); v.push(b); v.push(a) })
	vm.def("over", func(v *forthVM) {
		if len(v.stack) < 2 {
			v.fail("over: stack underflow")
		}
		v.push(v.stack[len(v.stack)-2])
	})
	vm.def("rot", func(v *forthVM) {
		if len(v.stack) < 3 {
			v.fail("rot: stack underflow")
		}
		a := v.stack[len(v.stack)-3]
		copy(v.stack[len(v.stack)-3:], v.stack[len(v.stack)-2:])
		v.stack[len(v.stack)-1] = a
	})
	vm.def("-rot", func(v *forthVM) {
		if len(v.stack) < 3 {
			v.fail("-rot: stack underflow")
		}
		c := v.stack[len(v.stack)-1]
		copy(v.stack[len(v.stack)-2:], v.stack[len(v.stack)-3:])
		v.stack[len(v.stack)-3] = c
	})
	vm.def("nip", func(v *forthVM) { _, b := v.pop2(); v.push(b) })
	vm.def("tuck", func(v *forthVM) { a, b := v.pop2(); v.push(b); v.push(a); v.push(b) })
	vm.def("?dup", func(v *forthVM) {
		if len(v.stack) > 0 && v.stack[len(v.stack)-1] != 0 {
			v.push(v.stack[len(v.stack)-1])
		}
	})
	vm.def("depth", func(v *forthVM) { v.push(int64(len(v.stack))) })
	vm.def("2dup", func(v *forthVM) {
		if len(v.stack) < 2 {
			v.fail("2dup: stack underflow")
		}
		a := v.stack[len(v.stack)-2]
		b := v.stack[len(v.stack)-1]
		v.push(a)
		v.push(b)
	})
	vm.def("2drop", func(v *forthVM) { v.pop(); v.pop() })
	vm.def("2swap", func(v *forthVM) {
		if len(v.stack) < 4 {
			v.fail("2swap: stack underflow")
		}
		n := len(v.stack)
		v.stack[n-4], v.stack[n-2] = v.stack[n-2], v.stack[n-4]
		v.stack[n-3], v.stack[n-1] = v.stack[n-1], v.stack[n-3]
	})
	vm.def("pick", func(v *forthVM) {
		depth := int(v.pop())
		if depth < 0 || depth >= len(v.stack) {
			v.fail("pick: index out of range")
		}
		v.push(v.stack[len(v.stack)-1-depth])
	})

	// Arithmetic
	vm.def("+", func(v *forthVM) { a, b := v.pop2(); v.push(a + b) })
	vm.def("-", func(v *forthVM) { a, b := v.pop2(); v.push(a - b) })
	vm.def("*", func(v *forthVM) { a, b := v.pop2(); v.push(a * b) })
	vm.def("/", func(v *forthVM) {
		a, b := v.pop2()
		if b == 0 {
			v.fail("division by zero")
		}
		v.push(a / b)
	})
	vm.def("mod", func(v *forthVM) {
		a, b := v.pop2()
		if b == 0 {
			v.fail("division by zero")
		}
		v.push(a % b)
	})
	vm.def("/mod", func(v *forthVM) {
		a, b := v.pop2()
		if b == 0 {
			v.fail("division by zero")
		}
		v.push(a % b)
		v.push(a / b)
	})
	vm.def("*/", func(v *forthVM) {
		c := v.pop()
		a, b := v.pop2()
		if c == 0 {
			v.fail("division by zero")
		}
		v.push(a * b / c)
	})
	vm.def("*/mod", func(v *forthVM) {
		c := v.pop()
		a, b := v.pop2()
		if c == 0 {
			v.fail("division by zero")
		}
		v.push(a * b % c)
		v.push(a * b / c)
	})
	vm.def("negate", func(v *forthVM) { v.push(-v.pop()) })
	vm.def("abs", func(v *forthVM) {
		value := v.pop()
		if value < 0 {
			value = -value
		}
		v.push(value)
	})
	vm.def("min", func(v *forthVM) {
		a, b := v.pop2()
		if a < b {
			v.push(a)
		} else {
			v.push(b)
		}
	})
	vm.def("max", func(v *forthVM) {
		a, b := v.pop2()
		if a > b {
			v.push(a)
		} else {
			v.push(b)
		}
	})
	vm.def("1+", func(v *forthVM) { v.push(v.pop() + 1) })
	vm.def("1-", func(v *forthVM) { v.push(v.pop() - 1) })
	vm.def("2*", func(v *forthVM) { v.push(v.pop() * 2) })
	vm.def("2/", func(v *forthVM) { v.push(v.pop() / 2) })
	vm.def("and", func(v *forthVM) { a, b := v.pop2(); v.push(a & b) })
	vm.def("or", func(v *forthVM) { a, b := v.pop2(); v.push(a | b) })
	vm.def("xor", func(v *forthVM) { a, b := v.pop2(); v.push(a ^ b) })
	vm.def("invert", func(v *forthVM) { v.push(^v.pop()) })
	vm.def("lshift", func(v *forthVM) { a, b := v.pop2(); v.push(a << uint(b)) })
	vm.def("rshift", func(v *forthVM) { a, b := v.pop2(); v.push(a >> uint(b)) })

	// Comparisons (true is -1, false is 0)
	compare := func(name string, test func(a, b int64) bool) {
		vm.def(name, func(v *forthVM) {
			a, b := v.pop2()
			if test(a, b) {
				v.push(-1)
			} else {
				v.push(0)
			}
		})
	}
	compare("=", func(a, b int64) bool { return a == b })
	compare("<>", func(a, b int64) bool { return a != b })
	compare("<", func(a, b int64) bool { return a < b })
	compare(">", func(a, b int64) bool { return a > b })
	compare("<=", func(a, b int64) bool { return a <= b })
	compare(">=", func(a, b int64) bool { return a >= b })
	zeroCompare := func(name string, test func(a int64) bool) {
		vm.def(name, func(v *forthVM) {
			if test(v.pop()) {
				v.push(-1)
			} else {
				v.push(0)
			}
		})
	}
	zeroCompare("0=", func(a int64) bool { return a == 0 })
	zeroCompare("not", func(a int64) bool { return a == 0 })
	zeroCompare("0<>", func(a int64) bool { return a != 0 })
	zeroCompare("0<", func(a int64) bool { return a < 0 })
	zeroCompare("0>", func(a int64) bool { return a > 0 })

	// Memory
	vm.def("@", func(v *forthVM) { v.push(v.memory[v.pop()]) })
	vm.def("!", func(v *forthVM) { value, address := v.pop2(); v.memory[address] = value })
	vm.def("+!", func(v *forthVM) { value, address := v.pop2(); v.memory[address] += value })
	vm.def("c@", func(v *forthVM) { v.push(v.memory[v.pop()] & 0xff) })
	vm.def("c!", func(v *forthVM) { value, address := v.pop2(); v.memory[address] = value & 0xff })
	vm.def("cell+", func(v *forthVM) { v.push(v.pop() + 8) })
	vm.def("cells", func(v *forthVM) { v.push(v.pop() * 8) })
	vm.def("here", func(v *forthVM) { v.push(v.here) })
	vm.def("allot", func(v *forthVM) { v.here += v.pop() })
	vm.def(",", func(v *forthVM) { v.memory[v.here] = v.pop(); v.here += 8 })

	// Output
	vm.def(".", func(v *forthVM) {
		v.writeString(strings.ToUpper(strconv.FormatInt(v.pop(), int(v.base))) + " ")
	})
	vm.def("u.", func(v *forthVM) {
		v.writeString(strings.ToUpper(strconv.FormatUint(uint64(v.pop()), int(v.base))) + " ")
	})
	vm.def(".s", func(v *forthVM) {
		parts := make([]string, 0, len(v.stack))
		for _, value := range v.stack {
			parts = append(parts, strconv.FormatInt(value, 10))
		}
		v.writeString(fmt.Sprintf("<%d> %s ", len(v.stack), strings.Join(parts, " ")))
	})
	vm.def("emit", func(v *forthVM) { v.writeString(string(rune(byte(v.pop())))) })
	vm.def("cr", func(v *forthVM) { v.writeString("\n") })
	vm.def("space", func(v *forthVM) { v.writeString(" ") })
	vm.def("spaces", func(v *forthVM) {
		count := v.pop()
		if count > 0 {
			v.writeString(strings.Repeat(" ", int(count)))
		}
	})
	vm.def("type", func(v *forthVM) {
		length := v.pop()
		address := v.pop()
		if length < 0 {
			v.fail("type: negative length")
		}
		if address >= forthStringBase {
			index := address - forthStringBase - 1
			if index < 0 || index >= int64(len(v.strings)) {
				v.fail("type: bad string address")
			}
			text := v.strings[index]
			if length > int64(len(text)) {
				length = int64(len(text))
			}
			v.writeString(text[:length])
			return
		}
		for offset := int64(0); offset < length; offset++ {
			v.writeString(string(rune(byte(v.memory[address+offset]))))
		}
	})
	vm.def("key", func(v *forthVM) {
		value, err := v.in.ReadByte()
		if err != nil {
			v.push(0)
			return
		}
		v.push(int64(value))
	})
	vm.def("words", func(v *forthVM) {
		names := make([]string, 0, len(v.words))
		for name := range v.words {
			names = append(names, name)
		}
		sort.Strings(names)
		v.writeString(strings.Join(names, " ") + "\n")
	})
	vm.def("hex", func(v *forthVM) { v.base = 16 })
	vm.def("decimal", func(v *forthVM) { v.base = 10 })
	vm.def("true", func(v *forthVM) { v.push(-1) })
	vm.def("false", func(v *forthVM) { v.push(0) })
	vm.def("bl", func(v *forthVM) { v.push(32) })
	vm.def("bye", func(v *forthVM) { v.quit = true })

	// Control flow (immediate, compile-only)
	vm.defImmediate("if", func(v *forthVM) {
		v.requireCompiling("if")
		v.current.ops = append(v.current.ops, forthOp{kind: 'z'})
		v.ifStack = append(v.ifStack, len(v.current.ops)-1)
	})
	vm.defImmediate("else", func(v *forthVM) {
		v.requireCompiling("else")
		if len(v.ifStack) == 0 {
			v.fail("else without if")
		}
		index := v.ifStack[len(v.ifStack)-1]
		v.current.ops = append(v.current.ops, forthOp{kind: 'b'})
		v.current.ops[index].target = len(v.current.ops)
		v.ifStack[len(v.ifStack)-1] = len(v.current.ops) - 1
	})
	vm.defImmediate("then", func(v *forthVM) {
		v.requireCompiling("then")
		if len(v.ifStack) == 0 {
			v.fail("then without if")
		}
		index := v.ifStack[len(v.ifStack)-1]
		v.ifStack = v.ifStack[:len(v.ifStack)-1]
		v.current.ops[index].target = len(v.current.ops)
	})
	vm.defImmediate("begin", func(v *forthVM) {
		v.requireCompiling("begin")
		v.beginStack = append(v.beginStack, len(v.current.ops))
	})
	vm.defImmediate("until", func(v *forthVM) {
		v.requireCompiling("until")
		if len(v.beginStack) == 0 {
			v.fail("until without begin")
		}
		index := v.beginStack[len(v.beginStack)-1]
		v.beginStack = v.beginStack[:len(v.beginStack)-1]
		v.current.ops = append(v.current.ops, forthOp{kind: 'z', target: index})
	})
	vm.defImmediate("again", func(v *forthVM) {
		v.requireCompiling("again")
		if len(v.beginStack) == 0 {
			v.fail("again without begin")
		}
		index := v.beginStack[len(v.beginStack)-1]
		v.beginStack = v.beginStack[:len(v.beginStack)-1]
		v.current.ops = append(v.current.ops, forthOp{kind: 'b', target: index})
	})
	vm.defImmediate("while", func(v *forthVM) {
		v.requireCompiling("while")
		if len(v.beginStack) == 0 {
			v.fail("while without begin")
		}
		v.current.ops = append(v.current.ops, forthOp{kind: 'z'})
		v.whileStack = append(v.whileStack, len(v.current.ops)-1)
	})
	vm.defImmediate("repeat", func(v *forthVM) {
		v.requireCompiling("repeat")
		if len(v.beginStack) == 0 || len(v.whileStack) == 0 {
			v.fail("repeat without begin/while")
		}
		begin := v.beginStack[len(v.beginStack)-1]
		v.beginStack = v.beginStack[:len(v.beginStack)-1]
		v.current.ops = append(v.current.ops, forthOp{kind: 'b', target: begin})
		whileIndex := v.whileStack[len(v.whileStack)-1]
		v.whileStack = v.whileStack[:len(v.whileStack)-1]
		v.current.ops[whileIndex].target = len(v.current.ops)
	})
	vm.defImmediate("do", func(v *forthVM) {
		v.requireCompiling("do")
		v.compileCall("(do)")
		v.loopStack = append(v.loopStack, len(v.current.ops))
	})
	vm.defImmediate("loop", func(v *forthVM) {
		v.requireCompiling("loop")
		if len(v.loopStack) == 0 {
			v.fail("loop without do")
		}
		target := v.loopStack[len(v.loopStack)-1]
		v.loopStack = v.loopStack[:len(v.loopStack)-1]
		v.current.ops = append(v.current.ops, forthOp{kind: 'o', target: target})
	})
	vm.def("(do)", func(v *forthVM) {
		start := v.pop()
		limit := v.pop()
		v.rstack = append(v.rstack, limit, start)
	})
	vm.def("i", func(v *forthVM) {
		if len(v.rstack) == 0 {
			v.fail("i: return stack underflow")
		}
		v.push(v.rstack[len(v.rstack)-1])
	})
	vm.defImmediate("exit", func(v *forthVM) {
		if v.compiling {
			v.current.ops = append(v.current.ops, forthOp{kind: 'x'})
		}
	})
	vm.defImmediate("recurse", func(v *forthVM) {
		v.requireCompiling("recurse")
		if v.current == nil {
			v.fail("recurse outside a definition")
		}
		v.current.ops = append(v.current.ops, forthOp{kind: 'c', word: v.current})
	})
	vm.defImmediate("literal", func(v *forthVM) {
		v.requireCompiling("literal")
		v.current.ops = append(v.current.ops, forthOp{kind: 'l', number: v.pop()})
	})
}
