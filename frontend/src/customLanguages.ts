import type * as MonacoModule from 'monaco-editor'

type MonacoApi = typeof MonacoModule
type Rule = [RegExp, string | Record<string, unknown>, ...string[]] | { include: string }

type WordSpec = {
  id: string
  aliases?: string[]
  extensions?: string[]
  filenames?: string[]
  keywords: string[]
  types?: string[]
  builtins?: string[]
  lineComment?: string
  blockComment?: [string, string]
  caseInsensitive?: boolean
  extraRoot?: Rule[]
}

function escapeRegExp(text: string): string {
  return text.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
}

function registerSimple(monaco: MonacoApi, spec: WordSpec) {
  if (monaco.languages.getLanguages().some(language => language.id === spec.id)) return
  monaco.languages.register({
    id: spec.id,
    aliases: spec.aliases,
    extensions: spec.extensions,
    filenames: spec.filenames,
  })

  const keywords = spec.caseInsensitive ? spec.keywords.map(word => word.toLowerCase()) : spec.keywords
  const types = spec.caseInsensitive
    ? (spec.types || []).map(word => word.toLowerCase())
    : (spec.types || [])
  const builtins = spec.caseInsensitive
    ? (spec.builtins || []).map(word => word.toLowerCase())
    : (spec.builtins || [])

  const root: Rule[] = []
  if (spec.lineComment) {
    root.push([new RegExp(escapeRegExp(spec.lineComment) + '.*$'), 'comment'])
  }
  if (spec.blockComment) {
    root.push([new RegExp(escapeRegExp(spec.blockComment[0])), 'comment', '@blockComment'])
  }
  root.push([/"(?:[^"\\]|\\.)*"/, 'string'])
  root.push([/'(?:[^'\\]|\\.)*'/, 'string'])
  root.push([/`(?:[^`\\]|\\.)*`/, 'string'])
  if (spec.extraRoot) root.push(...spec.extraRoot)
  root.push(
    [/0[xX][0-9a-fA-F_]+/, 'number.hex'],
    [/0[bB][01_]+/, 'number.binary'],
    [/\d[\d_]*(?:\.\d+)?(?:[eE][+-]?\d+)?/, 'number'],
    [/[a-zA-Z_$~][\w$]*/, {
      cases: { '@typeKeywords': 'type', '@keywords': 'keyword', '@builtins': 'predefined', '@default': 'identifier' },
    }],
    [/[{}()\[\]]/, '@brackets'],
    [/[=><!~?:&|+\-*/%^]+/, 'operator'],
    [/[;,.]/, 'delimiter'],
    [/\s+/, ''],
  )

  const tokenizer: Record<string, unknown> = { root }
  if (spec.blockComment) {
    const end = new RegExp(escapeRegExp(spec.blockComment[1]))
    tokenizer.blockComment = [
      [end, 'comment', '@pop'],
      [/.*/, 'comment'],
    ]
  }

  monaco.languages.setMonarchTokensProvider(spec.id, {
    defaultToken: '',
    ignoreCase: spec.caseInsensitive ?? false,
    keywords,
    typeKeywords: types,
    builtins,
    tokenizer,
  } as unknown as MonacoModule.languages.IMonarchLanguage)

  monaco.languages.setLanguageConfiguration(spec.id, {
    comments: {
      lineComment: spec.lineComment,
      blockComment: spec.blockComment,
    },
    brackets: [['{', '}'], ['[', ']'], ['(', ')']],
    autoClosingPairs: [
      { open: '{', close: '}' },
      { open: '[', close: ']' },
      { open: '(', close: ')' },
      { open: '"', close: '"', notIn: ['string'] },
      { open: "'", close: "'", notIn: ['string'] },
    ],
    surroundingPairs: [
      { open: '{', close: '}' },
      { open: '[', close: ']' },
      { open: '(', close: ')' },
      { open: '"', close: '"' },
      { open: "'", close: "'" },
    ],
  })
}

const WORDS: WordSpec[] = [
  {
    id: 'zig', aliases: ['Zig'], extensions: ['.zig', '.zon'], lineComment: '//',
    keywords: ['const', 'var', 'fn', 'return', 'if', 'else', 'while', 'for', 'switch', 'break', 'continue', 'defer', 'errdefer', 'struct', 'enum', 'union', 'error', 'try', 'catch', 'orelse', 'and', 'or', 'async', 'await', 'suspend', 'resume', 'nosuspend', 'unreachable', 'export', 'extern', 'pub', 'inline', 'noinline', 'comptime', 'usingnamespace', 'test', 'threadlocal', 'linksection', 'align', 'allowzero', 'volatile', 'asm', 'callconv'],
    types: ['i8', 'i16', 'i32', 'i64', 'i128', 'u8', 'u16', 'u32', 'u64', 'u128', 'isize', 'usize', 'f16', 'f32', 'f64', 'f80', 'f128', 'bool', 'void', 'anyerror', 'anytype', 'type', 'comptime_int', 'comptime_float', 'noreturn'],
    extraRoot: [[/@[A-Za-z_]\w*/, 'predefined']],
  },
  {
    id: 'nim', aliases: ['Nim'], extensions: ['.nim', '.nims'], lineComment: '#', blockComment: ['#[', ']#'],
    keywords: ['proc', 'func', 'method', 'iterator', 'converter', 'template', 'macro', 'type', 'var', 'let', 'const', 'if', 'elif', 'else', 'for', 'while', 'case', 'of', 'when', 'return', 'discard', 'yield', 'try', 'except', 'finally', 'raise', 'block', 'break', 'continue', 'import', 'from', 'export', 'include', 'as', 'do', 'end', 'in', 'is', 'isnot', 'not', 'nil', 'true', 'false', 'and', 'or', 'xor', 'shl', 'shr', 'div', 'mod', 'static', 'ref', 'ptr', 'object', 'tuple', 'distinct', 'concept', 'enum', 'array', 'seq', 'set', 'with', 'defer', 'mixin'],
    types: ['int', 'int8', 'int16', 'int32', 'int64', 'uint', 'uint8', 'uint16', 'uint32', 'uint64', 'float', 'float32', 'float64', 'bool', 'char', 'string', 'cstring', 'byte', 'range', 'void', 'auto', 'any'],
  },
  {
    id: 'd', aliases: ['D'], extensions: ['.d', '.di'], lineComment: '//', blockComment: ['/*', '*/'],
    keywords: ['module', 'import', 'public', 'static', 'private', 'protected', 'if', 'else', 'while', 'for', 'foreach', 'foreach_reverse', 'switch', 'case', 'default', 'break', 'continue', 'return', 'struct', 'class', 'interface', 'enum', 'template', 'mixin', 'alias', 'this', 'super', 'new', 'cast', 'typeof', 'delegate', 'function', 'try', 'catch', 'finally', 'throw', 'scope', 'assert', 'unittest', 'version', 'debug', 'pragma', 'in', 'out', 'ref', 'lazy', 'pure', 'nothrow', 'shared', '__gshared', 'with', 'is', 'as'],
    types: ['void', 'bool', 'byte', 'ubyte', 'short', 'ushort', 'int', 'uint', 'long', 'ulong', 'float', 'double', 'real', 'char', 'wchar', 'dchar', 'string', 'size_t', 'ptrdiff_t'],
  },
  {
    id: 'crystal', aliases: ['Crystal'], extensions: ['.cr'], lineComment: '#',
    keywords: ['def', 'end', 'class', 'module', 'struct', 'if', 'elsif', 'else', 'unless', 'while', 'until', 'case', 'when', 'then', 'begin', 'rescue', 'ensure', 'return', 'yield', 'require', 'include', 'extend', 'private', 'protected', 'abstract', 'true', 'false', 'nil', 'self', 'super', 'and', 'or', 'not', 'in', 'do', 'loop', 'break', 'next', 'alias', 'enum', 'macro', 'lib', 'fun', 'typeof', 'of', 'as', 'is_a?', 'nil?'],
    types: ['Int8', 'Int16', 'Int32', 'Int64', 'UInt8', 'UInt16', 'UInt32', 'UInt64', 'Float32', 'Float64', 'Bool', 'Char', 'String', 'Symbol', 'Array', 'Hash', 'Tuple', 'Nil', 'Void'],
  },
  {
    id: 'v', aliases: ['V'], extensions: ['.v', '.vsh'], lineComment: '//', blockComment: ['/*', '*/'],
    keywords: ['module', 'import', 'fn', 'struct', 'enum', 'union', 'interface', 'pub', 'mut', 'const', 'if', 'else', 'for', 'match', 'switch', 'case', 'return', 'break', 'continue', 'defer', 'go', 'spawn', 'select', 'or', 'err', 'none', 'true', 'false', 'unsafe', 'as', 'is', 'in', 'shared', 'lock', 'rlock', 'type', 'typeof'],
    types: ['string', 'int', 'i8', 'i16', 'i32', 'i64', 'u8', 'u16', 'u32', 'u64', 'f32', 'f64', 'bool', 'rune', 'voidptr', 'any', 'byte', 'usize', 'isize'],
  },
  {
    id: 'odin', aliases: ['Odin'], extensions: ['.odin'], lineComment: '//', blockComment: ['/*', '*/'],
    keywords: ['package', 'import', 'foreign', 'proc', 'struct', 'enum', 'union', 'bit_set', 'map', 'if', 'else', 'for', 'switch', 'case', 'break', 'continue', 'return', 'defer', 'using', 'in', 'out', 'cast', 'context', 'auto', 'distinct', 'matrix', 'vector', 'when', 'size_of', 'transmute', 'or_else', 'or_return', 'dynamic'],
    types: ['int', 'i8', 'i16', 'i32', 'i64', 'u8', 'u16', 'u32', 'u64', 'f32', 'f64', 'bool', 'string', 'rune', 'uintptr', 'rawptr', 'any', 'byte'],
  },
  {
    id: 'hare', aliases: ['Hare'], extensions: ['.ha'], lineComment: '//',
    keywords: ['use', 'let', 'const', 'type', 'fn', 'if', 'else', 'for', 'match', 'switch', 'case', 'return', 'break', 'continue', 'yield', 'defer', 'delete', 'free', 'alloc', 'new', 'static', 'export', 'nullable', 'insert', 'len', 'append', 'as', 'is', 'null', 'true', 'false'],
    types: ['int', 'i8', 'i16', 'i32', 'i64', 'u8', 'u16', 'u32', 'u64', 'f32', 'f64', 'bool', 'str', 'rune', 'size', 'uintptr', 'void'],
  },
  {
    id: 'ada', aliases: ['Ada'], extensions: ['.adb', '.ads'], lineComment: '--', caseInsensitive: true,
    keywords: ['procedure', 'function', 'begin', 'end', 'if', 'then', 'elsif', 'else', 'case', 'when', 'loop', 'for', 'while', 'in', 'out', 'inout', 'is', 'declare', 'type', 'subtype', 'package', 'with', 'use', 'return', 'null', 'exit', 'array', 'record', 'new', 'range', 'others', 'and', 'or', 'not', 'mod', 'rem', 'abs', 'constant', 'renames', 'limited', 'private', 'separate', 'abstract', 'tagged', 'interface', 'overriding', 'aliased', 'access', 'all', 'raise', 'exception', 'pragma'],
    types: ['integer', 'natural', 'positive', 'float', 'boolean', 'character', 'string', 'duration', 'long_integer'],
  },
  {
    id: 'fortran', aliases: ['Fortran'], extensions: ['.f', '.f77', '.f90', '.f95', '.f03', '.f08', '.for'], lineComment: '!', caseInsensitive: true,
    keywords: ['program', 'subroutine', 'function', 'end', 'if', 'then', 'else', 'elseif', 'do', 'while', 'select', 'case', 'call', 'return', 'implicit', 'none', 'print', 'write', 'read', 'stop', 'continue', 'cycle', 'exit', 'module', 'contains', 'use', 'only', 'result', 'pure', 'recursive', 'elemental', 'integer', 'real', 'double', 'precision', 'complex', 'logical', 'character', 'dimension', 'allocatable', 'parameter', 'intent', 'in', 'out', 'inout', 'common', 'equivalence', 'data', 'go', 'to', 'assign', 'format', 'open', 'close', 'inquire', 'rewind', 'backspace'],
    types: ['integer', 'real', 'double', 'complex', 'logical', 'character'],
  },
  {
    id: 'cobol', aliases: ['COBOL'], extensions: ['.cob', '.cbl', '.cpy'], lineComment: '*>', caseInsensitive: true,
    keywords: ['identification', 'division', 'program-id', 'environment', 'data', 'procedure', 'working-storage', 'section', 'pic', 'picture', 'value', 'move', 'to', 'add', 'subtract', 'multiply', 'divide', 'display', 'accept', 'if', 'else', 'end-if', 'perform', 'until', 'varying', 'stop', 'run', 'open', 'close', 'read', 'write', 'fd', 'redefines', 'compute', 'giving', 'remainder', 'occurs', 'indexed', 'by', 'binary', 'comp', 'comp-3', 'usage', 'string', 'unstring', 'concatenate'],
    types: ['pic', 'comp', 'comp-3'],
  },
  {
    id: 'asm', aliases: ['Assembly', 'GAS'], extensions: ['.asm', '.s'], lineComment: ';',
    keywords: ['mov', 'lea', 'add', 'sub', 'mul', 'imul', 'div', 'idiv', 'inc', 'dec', 'and', 'or', 'xor', 'not', 'shl', 'shr', 'sal', 'sar', 'push', 'pop', 'call', 'ret', 'jmp', 'je', 'jne', 'jz', 'jnz', 'jg', 'jge', 'jl', 'jle', 'ja', 'jae', 'jb', 'jbe', 'cmp', 'test', 'syscall', 'int', 'nop', 'hlt', 'loop', 'leave', 'enter', 'xchg', 'cdq', 'cqo', 'setz', 'setnz', 'section', 'global', 'extern', 'bits', 'org'],
    types: ['eax', 'ebx', 'ecx', 'edx', 'esi', 'edi', 'ebp', 'esp', 'rax', 'rbx', 'rcx', 'rdx', 'rsi', 'rdi', 'rbp', 'rsp', 'r8', 'r9', 'r10', 'r11', 'r12', 'r13', 'r14', 'r15', 'ax', 'bx', 'cx', 'dx', 'al', 'ah', 'bl', 'bh', 'cl', 'ch', 'dl', 'dh'],
    extraRoot: [
      [/\.[A-Za-z_]\w*/, 'keyword'],
      [/%[A-Za-z_]\w*/, 'keyword'],
      [/@[A-Za-z_]\w*/, 'variable'],
    ],
  },
  {
    id: 'nasm', aliases: ['NASM'], extensions: ['.nasm'], lineComment: ';',
    keywords: ['mov', 'lea', 'add', 'sub', 'mul', 'imul', 'div', 'idiv', 'inc', 'dec', 'and', 'or', 'xor', 'not', 'shl', 'shr', 'push', 'pop', 'call', 'ret', 'jmp', 'je', 'jne', 'jz', 'jnz', 'jg', 'jge', 'jl', 'jle', 'ja', 'jae', 'jb', 'jbe', 'cmp', 'test', 'syscall', 'int', 'nop', 'hlt', 'loop', 'leave', 'enter', 'xchg', 'section', 'segment', 'global', 'extern', 'db', 'dw', 'dd', 'dq', 'resb', 'resw', 'resd', 'resq', 'equ', 'times', 'bits', 'org', 'default', 'rel'],
    types: ['eax', 'ebx', 'ecx', 'edx', 'esi', 'edi', 'ebp', 'esp', 'rax', 'rbx', 'rcx', 'rdx', 'rsi', 'rdi', 'rbp', 'rsp', 'r8', 'r9', 'r10', 'r11', 'r12', 'r13', 'r14', 'r15', 'al', 'ah', 'bl', 'bh', 'cl', 'ch', 'dl', 'dh'],
    extraRoot: [
      [/%[A-Za-z_]\w*/, 'keyword'],
      [/%[+-]{1,2}[A-Za-z_]\w*/, 'keyword'],
    ],
  },
  {
    id: 'haskell', aliases: ['Haskell'], extensions: ['.hs', '.lhs'], lineComment: '--', blockComment: ['{-', '-}'],
    keywords: ['module', 'import', 'qualified', 'as', 'hiding', 'where', 'data', 'type', 'newtype', 'class', 'instance', 'deriving', 'do', 'let', 'in', 'if', 'then', 'else', 'case', 'of', 'foreign', 'default', 'infixl', 'infixr', 'infix', 'forall', 'family', 'module', 'mdo'],
    types: ['Int', 'Integer', 'Float', 'Double', 'Char', 'String', 'Bool', 'Maybe', 'Either', 'IO', 'Word', 'Ordering'],
  },
  {
    id: 'ocaml', aliases: ['OCaml'], extensions: ['.ml', '.mli'], blockComment: ['(*', '*)'],
    keywords: ['let', 'rec', 'in', 'fun', 'function', 'match', 'with', 'if', 'then', 'else', 'begin', 'end', 'module', 'struct', 'sig', 'type', 'exception', 'try', 'raise', 'failwith', 'and', 'or', 'not', 'mod', 'land', 'lor', 'lxor', 'lsl', 'lsr', 'asr', 'open', 'include', 'mutable', 'val', 'method', 'object', 'class', 'inherit', 'new', 'true', 'false', 'Some', 'None', 'when', 'as', 'of', 'for', 'while', 'do', 'done', 'to', 'downto'],
    types: ['int', 'float', 'bool', 'char', 'string', 'bytes', 'list', 'option', 'array', 'unit'],
  },
  {
    id: 'sml', aliases: ['Standard ML', 'SML'], extensions: ['.sml', '.fun', '.sig'], blockComment: ['(*', '*)'],
    keywords: ['fun', 'val', 'datatype', 'type', 'exception', 'structure', 'signature', 'struct', 'end', 'sig', 'let', 'in', 'if', 'then', 'else', 'case', 'of', 'andalso', 'orelse', 'not', 'raise', 'handle', 'fn', 'with', 'open', 'local', 'infix', 'infixr', 'eqtype', 'where', 'abstype', 'ref', 'as', 'while', 'do'],
    types: ['int', 'real', 'string', 'char', 'bool', 'list', 'option', 'unit'],
  },
  {
    id: 'erlang', aliases: ['Erlang'], extensions: ['.erl', '.hrl'], lineComment: '%',
    keywords: ['after', 'begin', 'case', 'catch', 'cond', 'end', 'fun', 'if', 'let', 'of', 'receive', 'try', 'when', 'andalso', 'orelse', 'not', 'bnot', 'div', 'rem', 'band', 'bor', 'bxor', 'bsl', 'bsr', 'and', 'or', 'xor', 'module', 'export', 'import', 'record', 'spec', 'type', 'define', 'include', 'include_lib'],
    types: ['integer', 'float', 'atom', 'boolean', 'list', 'tuple', 'binary', 'pid', 'port', 'reference', 'fun', 'map', 'string'],
  },
  {
    id: 'matlab', aliases: ['MATLAB', 'Octave'], extensions: ['.mlx'], lineComment: '%', blockComment: ['%{', '%}'],
    keywords: ['function', 'end', 'if', 'elseif', 'else', 'switch', 'case', 'otherwise', 'for', 'while', 'break', 'continue', 'return', 'try', 'catch', 'global', 'persistent', 'classdef', 'properties', 'methods', 'events', 'parfor', 'spmd', 'arguments'],
    types: ['double', 'single', 'int8', 'int16', 'int32', 'int64', 'uint8', 'uint16', 'uint32', 'uint64', 'logical', 'char', 'string', 'struct', 'cell', 'table'],
  },
  {
    id: 'raku', aliases: ['Raku', 'Perl 6'], extensions: ['.raku', '.p6', '.pm6'], lineComment: '#',
    keywords: ['use', 'my', 'our', 'sub', 'method', 'class', 'role', 'module', 'if', 'elsif', 'else', 'unless', 'while', 'until', 'for', 'loop', 'given', 'when', 'default', 'return', 'last', 'next', 'redo', 'say', 'print', 'put', 'die', 'warn', 'try', 'CATCH', 'has', 'is', 'does', 'multi', 'proto', 'only', 'unit', 'constant', 'state', 'augment', 'supersede'],
    types: ['Int', 'Num', 'Rat', 'Str', 'Bool', 'Array', 'Hash', 'List', 'Seq', 'Map', 'Set', 'Any', 'Mu'],
  },
  {
    id: 'verilog', aliases: ['Verilog'], extensions: ['.vh', '.vlog'], lineComment: '//', blockComment: ['/*', '*/'],
    keywords: ['module', 'endmodule', 'input', 'output', 'inout', 'wire', 'reg', 'integer', 'real', 'parameter', 'localparam', 'assign', 'always', 'initial', 'begin', 'end', 'if', 'else', 'case', 'endcase', 'for', 'while', 'repeat', 'forever', 'function', 'endfunction', 'task', 'endtask', 'generate', 'endgenerate', 'posedge', 'negedge', 'always_ff', 'always_comb', 'always_latch', 'logic', 'bit', 'byte', 'int', 'typedef', 'enum', 'struct', 'priority', 'unique'],
    types: ['wire', 'reg', 'logic', 'integer', 'real', 'bit', 'byte', 'int', 'time'],
  },
  {
    id: 'vhdl', aliases: ['VHDL'], extensions: ['.vhd', '.vhdl'], lineComment: '--', caseInsensitive: true,
    keywords: ['entity', 'architecture', 'signal', 'variable', 'constant', 'process', 'begin', 'end', 'if', 'elsif', 'else', 'case', 'when', 'for', 'loop', 'while', 'library', 'use', 'work', 'is', 'in', 'out', 'inout', 'buffer', 'generic', 'port', 'map', 'wait', 'until', 'rising_edge', 'falling_edge', 'component', 'generate', 'then', 'others', 'downto', 'to', 'type', 'subtype', 'package', 'function', 'procedure', 'return', 'null', 'and', 'or', 'not', 'xor', 'nand', 'nor', 'mod', 'rem', 'abs'],
    types: ['std_logic', 'std_logic_vector', 'integer', 'natural', 'positive', 'boolean', 'bit', 'bit_vector', 'string', 'real', 'time', 'unsigned', 'signed'],
  },
  {
    id: 'glsl', aliases: ['GLSL'], extensions: ['.glsl', '.vert', '.frag', '.geom', '.comp'], lineComment: '//', blockComment: ['/*', '*/'],
    keywords: ['uniform', 'attribute', 'varying', 'in', 'out', 'inout', 'layout', 'precision', 'highp', 'mediump', 'lowp', 'void', 'bool', 'int', 'uint', 'float', 'vec2', 'vec3', 'vec4', 'ivec2', 'ivec3', 'ivec4', 'uvec2', 'uvec3', 'uvec4', 'bvec2', 'bvec3', 'bvec4', 'mat2', 'mat3', 'mat4', 'sampler2D', 'samplerCube', 'if', 'else', 'for', 'while', 'do', 'return', 'break', 'continue', 'discard', 'switch', 'case', 'default', 'struct', 'const', 'true', 'false'],
    types: ['vec2', 'vec3', 'vec4', 'mat2', 'mat3', 'mat4', 'float', 'int', 'uint', 'bool', 'sampler2D'],
  },
  {
    id: 'cuda', aliases: ['CUDA', 'CUDA C++'], extensions: ['.cu', '.cuh'], lineComment: '//', blockComment: ['/*', '*/'],
    keywords: ['__global__', '__device__', '__host__', '__shared__', '__constant__', '__managed__', '__launch_bounds__', '__syncthreads', '__restrict__', 'if', 'else', 'for', 'while', 'do', 'switch', 'case', 'default', 'break', 'continue', 'return', 'struct', 'class', 'enum', 'union', 'namespace', 'using', 'template', 'typename', 'try', 'catch', 'throw', 'new', 'delete', 'const', 'static', 'extern', 'volatile', 'inline', 'virtual', 'public', 'private', 'protected', 'true', 'false', 'nullptr', 'this'],
    types: ['bool', 'char', 'short', 'int', 'long', 'float', 'double', 'void', 'size_t', 'dim3', 'uint', 'int8_t', 'int16_t', 'int32_t', 'int64_t', 'uint8_t', 'uint16_t', 'uint32_t', 'uint64_t'],
    extraRoot: [
      [/#\s*[a-zA-Z_]+/, 'keyword'],
      [/\b(?:threadIdx|blockIdx|blockDim|gridDim)\b(?=\s*\.)/, 'predefined'],
      [/\b(?:syncthreads|atomicAdd|atomicSub|atomicMax|atomicMin|atomicCAS)\b/, 'predefined'],
    ],
  },
  {
    id: 'cmake', aliases: ['CMake'], filenames: ['CMakeLists.txt'], lineComment: '#', caseInsensitive: true,
    keywords: ['cmake_minimum_required', 'project', 'add_executable', 'add_library', 'target_link_libraries', 'target_include_directories', 'target_compile_options', 'target_compile_definitions', 'target_sources', 'set', 'option', 'include', 'find_package', 'fetchcontent', 'if', 'elseif', 'else', 'endif', 'foreach', 'endforeach', 'function', 'endfunction', 'macro', 'endmacro', 'message', 'install', 'configure_file', 'file', 'string', 'list', 'enable_testing', 'add_test', 'add_subdirectory', 'set_target_properties', 'foreach', 'while', 'endwhile', 'return', 'break', 'continue'],
    extraRoot: [
      [/\$\{[^}]*\}/, 'variable'],
      [/\b(?:AND|OR|NOT|STREQUAL|EQUAL|LESS|GREATER|MATCHES|VERSION_LESS|VERSION_GREATER|DEFINED|EXISTS|IS_DIRECTORY|COMMAND|TRUE|FALSE|ON|OFF)\b/, 'keyword'],
    ],
  },
  {
    id: 'awk', aliases: ['AWK'], extensions: ['.awk'], lineComment: '#',
    keywords: ['BEGIN', 'END', 'function', 'if', 'else', 'while', 'for', 'do', 'break', 'continue', 'return', 'next', 'nextfile', 'delete', 'print', 'printf', 'getline', 'in'],
    builtins: ['length', 'substr', 'index', 'split', 'sub', 'gsub', 'match', 'sprintf', 'tolower', 'toupper', 'system', 'close', 'sqrt', 'exp', 'log', 'sin', 'cos', 'atan2', 'int', 'rand', 'srand'],
  },
  {
    id: 'typst', aliases: ['Typst'], extensions: ['.typ'], lineComment: '//', blockComment: ['/*', '*/'],
    keywords: ['let', 'set', 'show', 'if', 'else', 'for', 'while', 'import', 'include', 'return', 'function', 'none', 'auto', 'true', 'false', 'in', 'not', 'and', 'or', 'context', 'as', 'where'],
    extraRoot: [[/#[a-zA-Z_]\w*/, 'keyword']],
  },
  {
    id: 'vala', aliases: ['Vala'], extensions: ['.vala', '.vapi'], lineComment: '//', blockComment: ['/*', '*/'],
    keywords: ['public', 'private', 'protected', 'internal', 'static', 'const', 'var', 'class', 'struct', 'interface', 'enum', 'if', 'else', 'for', 'foreach', 'while', 'do', 'switch', 'case', 'default', 'break', 'continue', 'return', 'yield', 'new', 'try', 'catch', 'finally', 'throw', 'lock', 'async', 'await', 'owned', 'unowned', 'weak', 'signal', 'property', 'construct', 'namespace', 'using', 'base', 'this', 'true', 'false', 'null', 'as', 'is', 'in', 'out', 'ref', 'override', 'virtual', 'abstract', 'sealed'],
    types: ['int', 'uint', 'long', 'ulong', 'short', 'ushort', 'char', 'uchar', 'float', 'double', 'bool', 'string', 'void', 'var', 'size_t', 'ssize_t'],
  },
  {
    id: 'haxe', aliases: ['Haxe'], extensions: ['.hx'], lineComment: '//', blockComment: ['/*', '*/'],
    keywords: ['class', 'interface', 'enum', 'typedef', 'abstract', 'function', 'var', 'final', 'static', 'public', 'private', 'inline', 'override', 'dynamic', 'if', 'else', 'for', 'while', 'do', 'switch', 'case', 'default', 'try', 'catch', 'throw', 'return', 'new', 'this', 'super', 'import', 'package', 'using', 'macro', 'extends', 'implements', 'in', 'cast', 'untyped', 'trace'],
    types: ['Int', 'Float', 'Bool', 'String', 'Void', 'Dynamic', 'Array', 'Map', 'Null', 'Any'],
  },
  {
    id: 'groovy', aliases: ['Groovy'], extensions: ['.groovy', '.gvy', '.gy', '.gsh'], lineComment: '//', blockComment: ['/*', '*/'],
    keywords: ['def', 'class', 'interface', 'trait', 'if', 'else', 'for', 'while', 'switch', 'case', 'default', 'break', 'continue', 'return', 'try', 'catch', 'finally', 'throw', 'import', 'package', 'as', 'static', 'final', 'public', 'private', 'protected', 'new', 'this', 'super', 'true', 'false', 'null', 'var', 'void', 'assert', 'in', 'instanceof'],
    types: ['int', 'long', 'float', 'double', 'boolean', 'char', 'String', 'Object', 'List', 'Map', 'Set', 'Closure'],
  },
  {
    id: 'elm', aliases: ['Elm'], extensions: ['.elm'], lineComment: '--', blockComment: ['{-', '-}'],
    keywords: ['module', 'exposing', 'import', 'as', 'type', 'alias', 'if', 'then', 'else', 'case', 'of', 'let', 'in', 'port', 'where', 'effect'],
    types: ['Int', 'Float', 'Bool', 'String', 'Char', 'List', 'Maybe', 'Result', 'Cmd', 'Sub', 'Html'],
  },
  {
    id: 'ballerina', aliases: ['Ballerina'], extensions: ['.bal'], lineComment: '//',
    keywords: ['import', 'public', 'function', 'service', 'resource', 'type', 'record', 'object', 'class', 'enum', 'if', 'else', 'while', 'foreach', 'return', 'check', 'panic', 'var', 'const', 'final', 'remote', 'isolated', 'transactional', 'match', 'in', 'is', 'as', 'new', 'true', 'false', 'nil', 'error', 'stream', 'table', 'map'],
    types: ['int', 'float', 'decimal', 'string', 'boolean', 'byte', 'anydata', 'json', 'xml', 'error', 'future'],
  },
  {
    id: 'nix', aliases: ['Nix'], extensions: ['.nix'], lineComment: '#', blockComment: ['/*', '*/'],
    keywords: ['let', 'in', 'with', 'rec', 'inherit', 'if', 'then', 'else', 'assert', 'import', 'or'],
    builtins: ['builtins', 'true', 'false', 'null', 'abort', 'baseNameOf', 'dirOf', 'isNull', 'map', 'removeAttrs', 'throw', 'toString', 'derivation'],
  },
]

function registerForth(monaco: MonacoApi) {
  if (monaco.languages.getLanguages().some(language => language.id === 'forth')) return
  monaco.languages.register({ id: 'forth', aliases: ['Forth'], extensions: ['.fth', '.forth', '.4th'] })
  monaco.languages.setMonarchTokensProvider('forth', {
    defaultToken: '',
    ignoreCase: true,
    keywords: ['if', 'else', 'then', 'begin', 'until', 'while', 'repeat', 'again', 'do', 'loop', 'variable', 'constant', 'immediate', 'recurse', 'exit', 'true', 'false', 'bye', 'hex', 'decimal', 'bl', 'literal'],
    builtins: ['dup', 'drop', 'swap', 'over', 'rot', '-rot', 'nip', 'tuck', '?dup', 'depth', '2dup', '2drop', '2swap', 'pick', '+', '-', '*', '/', 'mod', '/mod', '*/', '*/mod', 'negate', 'abs', 'min', 'max', '1+', '1-', '2*', '2/', 'and', 'or', 'xor', 'invert', 'lshift', 'rshift', '=', '<>', '<', '>', '<=', '>=', '0=', '0<>', '0<', '0>', 'not', '@', '!', '+!', 'c@', 'c!', 'cell+', 'cells', 'here', 'allot', ',', '.', 'u.', '.s', 'emit', 'cr', 'space', 'spaces', 'type', 'key', 'words', 'char'],
    tokenizer: {
      root: [
        [/\\[^\n]*/, 'comment'],
        [/\([^)]*\)/, 'comment'],
        [/\.\"[^"]*\"/, 'string'],
        [/s\"[^"]*\"/, 'string'],
        [/[+-]?\d+/, 'number'],
        [/[:;]/, 'keyword'],
        [/[A-Za-z_][\w?]*/, {
          cases: { '@keywords': 'keyword', '@builtins': 'predefined', '@default': 'identifier' },
        }],
        [/[^\s]+/, {
          cases: { '@keywords': 'keyword', '@builtins': 'predefined', '@default': 'identifier' },
        }],
        [/\s+/, ''],
      ],
    },
  } as unknown as MonacoModule.languages.IMonarchLanguage)
  monaco.languages.setLanguageConfiguration('forth', {
    comments: { lineComment: '\\', blockComment: ['(', ')'] },
    brackets: [['(', ')']],
  })
}

function registerBrainfuck(monaco: MonacoApi) {
  if (monaco.languages.getLanguages().some(language => language.id === 'brainfuck')) return
  monaco.languages.register({ id: 'brainfuck', aliases: ['Brainfuck', 'Brainfuck'], extensions: ['.bf', '.b'] })
  monaco.languages.setMonarchTokensProvider('brainfuck', {
    defaultToken: 'comment',
    tokenizer: {
      root: [
        [/[+\-<>]/, 'operator'],
        [/[.,]/, 'function'],
        [/\[|\]/, 'keyword.control'],
        [/[^+\-<>.,\[\]]+/, 'comment'],
      ],
    },
  } as unknown as MonacoModule.languages.IMonarchLanguage)
  monaco.languages.setLanguageConfiguration('brainfuck', { brackets: [['[', ']']] })
}

function registerBefunge(monaco: MonacoApi) {
  if (monaco.languages.getLanguages().some(language => language.id === 'befunge')) return
  monaco.languages.register({ id: 'befunge', aliases: ['Befunge-93'], extensions: ['.b93', '.bf93'] })
  monaco.languages.setMonarchTokensProvider('befunge', {
    defaultToken: 'comment',
    tokenizer: {
      root: [
        [/[0-9]/, 'number'],
        [/[><^v?_|&!+\-*/\\`%$.:,#gp@"]/, 'keyword'],
        [/[^0-9><^v?_|&!+\-*/\\`%$.:,#gp@"]+/, 'comment'],
      ],
    },
  } as unknown as MonacoModule.languages.IMonarchLanguage)
}

function registerUnderscoreComments(monaco: MonacoApi, id: string, aliases: string[], extensions: string[],
  keywords: string[], builtins: string[]) {
  if (monaco.languages.getLanguages().some(language => language.id === id)) return
  monaco.languages.register({ id, aliases, extensions })
  monaco.languages.setMonarchTokensProvider(id, {
    defaultToken: '',
    ignoreCase: true,
    keywords,
    builtins,
    tokenizer: {
      root: [
        [/;[^\n]*/, 'comment'],
        [/#\|/, 'comment', '@blockComment'],
        [/"(?:[^"\\]|\\.)*"/, 'string'],
        [/[()\[\]{}]/, '@brackets'],
        [/['`,]/, 'operator'],
        [/#[trf]|#\\./, 'constant'],
        [/[+-]?\d+\.?\d*(?:[eE][+-]?\d+)?/, 'number'],
        [/[A-Za-z_][\w?!*<>=/+-]*/, {
          cases: { '@keywords': 'keyword', '@builtins': 'predefined', '@default': 'identifier' },
        }],
        [/[^\s()\[\]{}";]+/, {
          cases: { '@keywords': 'keyword', '@builtins': 'predefined', '@default': 'identifier' },
        }],
        [/\s+/, ''],
      ],
      blockComment: [
        [/\|#/, 'comment', '@pop'],
        [/.*/, 'comment'],
      ],
    },
  } as unknown as MonacoModule.languages.IMonarchLanguage)
  monaco.languages.setLanguageConfiguration(id, {
    comments: { lineComment: ';', blockComment: ['#|', '|#'] },
    brackets: [['(', ')'], ['[', ']'], ['{', '}']],
  })
}

function registerProlog(monaco: MonacoApi) {
  if (monaco.languages.getLanguages().some(language => language.id === 'prolog')) return
  monaco.languages.register({ id: 'prolog', aliases: ['Prolog'], extensions: ['.pro', '.prolog'] })
  monaco.languages.setMonarchTokensProvider('prolog', {
    defaultToken: '',
    keywords: ['is', 'not', 'fail', 'true', 'false', 'mod', 'div', 'rem', 'and', 'or', 'xor'],
    builtins: ['member', 'append', 'length', 'reverse', 'select', 'findall', 'bagof', 'setof', 'between', 'succ', 'plus', 'minus', 'mult', 'print', 'write', 'writeln', 'nl', 'format', 'atom', 'number', 'string', 'assert', 'asserta', 'assertz', 'retract', 'consult', 'halt'],
    tokenizer: {
      root: [
        [/%[^\n]*/, 'comment'],
        [/\/\*/, 'comment', '@blockComment'],
        [/"(?:[^"\\]|\\.)*"/, 'string'],
        [/'[^']*'/, 'string'],
        [/[A-Z_][A-Za-z0-9_]*/, 'variable'],
        [/[a-z][A-Za-z0-9_]*/, {
          cases: { '@keywords': 'keyword', '@builtins': 'predefined', '@default': 'identifier' },
        }],
        [/\d+(?:\.\d+)?/, 'number'],
        [/:-|-->|\?-|->|\\\+/, 'operator'],
        [/[()[\]{},|;.!]/, 'delimiter'],
        [/\s+/, ''],
      ],
      blockComment: [
        [/\*\//, 'comment', '@pop'],
        [/.*/, 'comment'],
      ],
    },
  } as unknown as MonacoModule.languages.IMonarchLanguage)
  monaco.languages.setLanguageConfiguration('prolog', {
    comments: { lineComment: '%', blockComment: ['/*', '*/'] },
  })
}

function registerLatex(monaco: MonacoApi) {
  if (monaco.languages.getLanguages().some(language => language.id === 'latex')) return
  monaco.languages.register({ id: 'latex', aliases: ['LaTeX', 'TeX'], extensions: ['.tex', '.sty', '.cls'] })
  monaco.languages.setMonarchTokensProvider('latex', {
    defaultToken: '',
    tokenizer: {
      root: [
        [/%.*$/, 'comment'],
        [/\\(?:begin|end)\{[^}]*\}/, 'keyword'],
        [/\\[a-zA-Z@]+\*?/, 'keyword'],
        [/\$\$?/, 'string'],
        [/[{}]/, '@brackets'],
        [/\[[^\]]*\]/, 'attribute.name'],
        [/[^\\$%{}]+/, ''],
      ],
    },
  } as unknown as MonacoModule.languages.IMonarchLanguage)
  monaco.languages.setLanguageConfiguration('latex', {
    comments: { lineComment: '%' },
    brackets: [['{', '}'], ['[', ']'], ['(', ')']],
  })
}

function registerWat(monaco: MonacoApi) {
  if (monaco.languages.getLanguages().some(language => language.id === 'wat')) return
  monaco.languages.register({ id: 'wat', aliases: ['WebAssembly', 'WAST', 'WAT'], extensions: ['.wat', '.wast'] })
  monaco.languages.setMonarchTokensProvider('wat', {
    defaultToken: '',
    keywords: ['module', 'func', 'param', 'result', 'local', 'global', 'memory', 'table', 'data', 'elem', 'type', 'import', 'export', 'call', 'call_indirect', 'block', 'loop', 'if', 'then', 'else', 'end', 'br', 'br_if', 'return', 'drop', 'select', 'i32', 'i64', 'f32', 'f64', 'v128', 'funcref', 'externref', 'mut', 'const', 'offset', 'align', 'start', 'rec', 'sub'],
    tokenizer: {
      root: [
        [/;;[^\n]*/, 'comment'],
        [/\(;/, 'comment', '@blockComment'],
        [/"(?:[^"\\]|\\.)*"/, 'string'],
        [/[()]/, '@brackets'],
        [/\$[\w.$]+/, 'variable'],
        [/0x[0-9a-fA-F_]+|-?\d[\d_]*(?:\.\d+)?/, 'number'],
        [/[a-zA-Z_][\w.$]*/, {
          cases: { '@keywords': 'keyword', '@default': 'identifier' },
        }],
        [/[^\s()";]+/, { cases: { '@keywords': 'keyword', '@default': 'identifier' } }],
        [/\s+/, ''],
      ],
      blockComment: [
        [/;\)/, 'comment', '@pop'],
        [/\(;/, 'comment', '@push'],
        [/./, 'comment'],
      ],
    },
  } as unknown as MonacoModule.languages.IMonarchLanguage)
  monaco.languages.setLanguageConfiguration('wat', {
    comments: { lineComment: ';;', blockComment: ['(;', ';)'] },
    brackets: [['(', ')']],
  })
}

function registerMakefile(monaco: MonacoApi) {
  if (monaco.languages.getLanguages().some(language => language.id === 'makefile')) return
  monaco.languages.register({ id: 'makefile', aliases: ['Makefile'], filenames: ['Makefile', 'makefile', 'GNUmakefile'] })
  monaco.languages.setMonarchTokensProvider('makefile', {
    defaultToken: '',
    tokenizer: {
      root: [
        [/#[^\n]*/, 'comment'],
        [/^\t/, ''],
        [/^\s*[A-Za-z0-9_.%/-]+\s*:/, 'type'],
        [/\$[({][^)}]*[)}]|\$[A-Za-z_@<^?*]/, 'variable'],
        [/\b(?:include|-include|sinclude|define|endef|ifdef|ifndef|ifeq|ifneq|else|endif|export|unexport|override|vpath|PHONY|wildcard|patsubst|shell|foreach|eval|call|error|warning|info)\b/, 'keyword'],
        [/"/, 'string', '@string'],
        [/[A-Za-z_][\w.-]*/, 'identifier'],
        [/[^\s]+/, ''],
        [/\s+/, ''],
      ],
      string: [
        [/[^"]+/, 'string'],
        [/"/, 'string', '@pop'],
      ],
    },
  } as unknown as MonacoModule.languages.IMonarchLanguage)
  monaco.languages.setLanguageConfiguration('makefile', {
    comments: { lineComment: '#' },
  })
}

function registerSed(monaco: MonacoApi) {
  if (monaco.languages.getLanguages().some(language => language.id === 'sed')) return
  monaco.languages.register({ id: 'sed', aliases: ['Sed'], extensions: ['.sed'] })
  monaco.languages.setMonarchTokensProvider('sed', {
    defaultToken: '',
    keywords: ['s', 'a', 'i', 'c', 'd', 'p', 'q', 'Q', 'g', 'G', 'h', 'H', 'x', 'y', 'b', 't', 'T', 'n', 'N', 'P', 'D', 'w', 'W', 'r', 'R', 'e', 'l', 'z', 'F', 'v'],
    tokenizer: {
      root: [
        [/#[^\n]*/, 'comment'],
        [/\/(?:[^/\\]|\\.)*\//, 'string.regexp'],
        [/\\(?:[0-9]|[nrt])/, 'string.escape'],
        [/[a-zA-Z]/, { cases: { '@keywords': 'keyword', '@default': 'identifier' } }],
        [/[0-9,;$!{}]+/, 'number'],
        [/[^\s/\\]+/, 'identifier'],
        [/\s+/, ''],
      ],
    },
  } as unknown as MonacoModule.languages.IMonarchLanguage)
  monaco.languages.setLanguageConfiguration('sed', { comments: { lineComment: '#' } })
}

export function registerCustomLanguages(monaco: MonacoApi) {
  for (const spec of WORDS) {
    registerSimple(monaco, spec)
  }

  registerUnderscoreComments(monaco, 'commonlisp', ['Common Lisp', 'Lisp'], ['.lisp', '.lsp', '.cl', '.el'],
    ['defun', 'defmacro', 'defvar', 'defparameter', 'defconstant', 'defclass', 'defmethod', 'defgeneric', 'defstruct', 'defpackage', 'in-package', 'lambda', 'let', 'let*', 'flet', 'labels', 'if', 'when', 'unless', 'cond', 'case', 'ecase', 'loop', 'do', 'dolist', 'dotimes', 'return', 'return-from', 'progn', 'setq', 'setf', 'push', 'pop', 'incf', 'decf', 'block', 'tagbody', 'go', 'quote', 'function', 'and', 'or', 'not'],
    ['car', 'cdr', 'cadr', 'caddr', 'cons', 'list', 'append', 'reverse', 'length', 'nth', 'mapcar', 'mapc', 'remove-if', 'find', 'member', 'assoc', 'format', 'print', 'princ', 'prin1', 'terpri', 'write-line', 'read', 'eval', 'apply', 'funcall', 'nil', 't'])

  registerUnderscoreComments(monaco, 'racket', ['Racket'], ['.rkt', '.rktl'],
    ['define', 'define-syntax', 'define-values', 'define-struct', 'lambda', 'λ', 'let', 'let*', 'letrec', 'let-values', 'if', 'cond', 'case', 'and', 'or', 'not', 'when', 'unless', 'begin', 'set!', 'for', 'for/list', 'for/vector', 'map', 'filter', 'foldl', 'apply', 'require', 'provide', 'module', 'struct', 'match'],
    ['cons', 'car', 'cdr', 'list', 'append', 'reverse', 'length', 'member', 'assoc', 'hash', 'hash-ref', 'string-append', 'displayln', 'display', 'printf', 'println', 'null?', 'empty?', 'list?', 'cons?', 'string?', 'number?'])

  registerForth(monaco)
  registerBrainfuck(monaco)
  registerBefunge(monaco)
  registerProlog(monaco)
  registerLatex(monaco)
  registerWat(monaco)
  registerMakefile(monaco)
  registerSed(monaco)
}
