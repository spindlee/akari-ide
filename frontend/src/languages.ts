// Language metadata mirrored from languages.go. Keeping it in the frontend
// lets the editor pick a Monaco mode before the backend answers, and lets the
// Android WebView build work without round-trips.

export type LanguageInfo = {
  id: string
  name: string
  extensions: string[]
  filenames?: string[]
  monaco: string
  toolchains?: string[]
  note?: string
}

export const LANGUAGES: LanguageInfo[] = [
  // Compiled
  { id: 'c', name: 'C', extensions: ['c', 'h'], monaco: 'c', toolchains: ['cc', 'gcc', 'clang'] },
  { id: 'cpp', name: 'C++', extensions: ['cpp', 'cc', 'cxx', 'c++', 'hpp', 'hxx', 'hh', 'h++'], monaco: 'cpp', toolchains: ['c++', 'g++', 'clang++'] },
  { id: 'objective-c', name: 'Objective-C', extensions: ['m', 'mm'], monaco: 'objective-c', toolchains: ['cc', 'clang'] },
  { id: 'rust', name: 'Rust', extensions: ['rs'], monaco: 'rust', toolchains: ['rustc'] },
  { id: 'go', name: 'Go', extensions: ['go'], monaco: 'go', toolchains: ['go'] },
  { id: 'zig', name: 'Zig', extensions: ['zig', 'zon'], monaco: 'zig', toolchains: ['zig'] },
  { id: 'nim', name: 'Nim', extensions: ['nim', 'nims'], monaco: 'nim', toolchains: ['nim'] },
  { id: 'd', name: 'D', extensions: ['d', 'di'], monaco: 'd', toolchains: ['dmd', 'ldc2'] },
  { id: 'crystal', name: 'Crystal', extensions: ['cr'], monaco: 'crystal', toolchains: ['crystal'] },
  { id: 'v', name: 'V', extensions: ['v', 'vsh'], monaco: 'v', toolchains: ['v'] },
  { id: 'odin', name: 'Odin', extensions: ['odin'], monaco: 'odin', toolchains: ['odin'] },
  { id: 'hare', name: 'Hare', extensions: ['ha'], monaco: 'hare', toolchains: ['hare'] },
  { id: 'ada', name: 'Ada', extensions: ['adb', 'ads'], monaco: 'ada', toolchains: ['gnatmake'] },
  { id: 'pascal', name: 'Pascal', extensions: ['pas', 'pp', 'dpr'], monaco: 'pascal', toolchains: ['fpc'] },
  { id: 'fortran', name: 'Fortran', extensions: ['f', 'f77', 'f90', 'f95', 'f03', 'f08', 'for'], monaco: 'fortran', toolchains: ['gfortran'] },
  { id: 'cobol', name: 'COBOL', extensions: ['cob', 'cbl', 'cpy'], monaco: 'cobol', toolchains: ['cobc'] },
  { id: 'asm', name: 'Assembly (GAS)', extensions: ['asm', 's'], monaco: 'asm', toolchains: ['cc', 'gcc', 'clang'] },
  { id: 'nasm', name: 'NASM', extensions: ['nasm'], monaco: 'nasm', toolchains: ['nasm'] },
  { id: 'java', name: 'Java', extensions: ['java'], monaco: 'java', toolchains: ['javac'] },
  { id: 'kotlin', name: 'Kotlin', extensions: ['kt', 'kts'], monaco: 'kotlin', toolchains: ['kotlinc'] },
  { id: 'scala', name: 'Scala', extensions: ['scala', 'sc'], monaco: 'scala', toolchains: ['scala-cli'] },
  { id: 'groovy', name: 'Groovy', extensions: ['groovy', 'gvy', 'gy', 'gsh'], monaco: 'groovy', toolchains: ['groovy'] },
  { id: 'clojure', name: 'Clojure', extensions: ['clj', 'cljs', 'cljc', 'edn'], monaco: 'clojure', toolchains: ['clojure'] },
  { id: 'csharp', name: 'C#', extensions: ['cs'], monaco: 'csharp', toolchains: ['mcs', 'csc'] },
  { id: 'fsharp', name: 'F#', extensions: ['fs', 'fsi', 'fsx'], monaco: 'fsharp', toolchains: ['dotnet'] },
  { id: 'vbnet', name: 'Visual Basic .NET', extensions: ['vb'], monaco: 'vb', toolchains: ['vbnc'] },
  { id: 'swift', name: 'Swift', extensions: ['swift'], monaco: 'swift', toolchains: ['swiftc'] },
  { id: 'dart', name: 'Dart', extensions: ['dart'], monaco: 'dart', toolchains: ['dart'] },
  { id: 'julia', name: 'Julia', extensions: ['jl'], monaco: 'julia', toolchains: ['julia'] },
  { id: 'haskell', name: 'Haskell', extensions: ['hs', 'lhs'], monaco: 'haskell', toolchains: ['runghc'] },
  { id: 'ocaml', name: 'OCaml', extensions: ['ml', 'mli'], monaco: 'ocaml', toolchains: ['ocaml'] },
  { id: 'sml', name: 'Standard ML', extensions: ['sml', 'fun', 'sig'], monaco: 'sml', toolchains: ['sml'] },
  { id: 'erlang', name: 'Erlang', extensions: ['erl', 'hrl'], monaco: 'erlang', toolchains: ['escript'] },
  { id: 'elixir', name: 'Elixir', extensions: ['ex', 'exs'], monaco: 'elixir', toolchains: ['elixir'] },
  { id: 'lisp', name: 'Common Lisp', extensions: ['lisp', 'lsp', 'cl', 'el'], monaco: 'commonlisp', toolchains: ['sbcl', 'clisp'] },
  { id: 'scheme', name: 'Scheme', extensions: ['scm', 'ss', 'sls', 'sld'], monaco: 'scheme', toolchains: ['guile'] },
  { id: 'racket', name: 'Racket', extensions: ['rkt', 'rktl'], monaco: 'racket', toolchains: ['racket'] },
  { id: 'prolog', name: 'Prolog', extensions: ['pro', 'prolog'], monaco: 'prolog', toolchains: ['swipl'] },
  // Built-in engines
  { id: 'forth', name: 'Forth', extensions: ['fth', 'forth', '4th'], monaco: 'forth', toolchains: ['gforth'], note: "Uses gforth when installed, otherwise AKARI's built-in Forth interpreter." },
  { id: 'brainfuck', name: 'Brainfuck', extensions: ['bf', 'b'], monaco: 'brainfuck', toolchains: ['cc', 'gcc', 'clang'], note: 'Compiled to C with the system C compiler, with a built-in interpreter fallback.' },
  { id: 'befunge', name: 'Befunge-93', extensions: ['b93', 'bf93'], monaco: 'befunge', toolchains: ['cfunge'] },
  // Interpreted
  { id: 'python', name: 'Python', extensions: ['py', 'pyw', 'pyi'], monaco: 'python', toolchains: ['python3', 'python'] },
  { id: 'ruby', name: 'Ruby', extensions: ['rb', 'rake', 'gemspec', 'ru'], monaco: 'ruby', toolchains: ['ruby'] },
  { id: 'perl', name: 'Perl', extensions: ['pl', 'pm', 't'], monaco: 'perl', toolchains: ['perl'] },
  { id: 'php', name: 'PHP', extensions: ['php', 'phtml', 'php5'], monaco: 'php', toolchains: ['php'] },
  { id: 'lua', name: 'Lua', extensions: ['lua'], monaco: 'lua', toolchains: ['lua'] },
  { id: 'luau', name: 'Luau', extensions: ['luau'], monaco: 'lua', toolchains: ['luau'] },
  { id: 'tcl', name: 'Tcl', extensions: ['tcl'], monaco: 'tcl', toolchains: ['tclsh'] },
  { id: 'r', name: 'R', extensions: ['r', 'rmd'], monaco: 'r', toolchains: ['Rscript'] },
  { id: 'matlab', name: 'MATLAB / Octave', extensions: ['mlx'], monaco: 'matlab', toolchains: ['octave'] },
  { id: 'raku', name: 'Raku', extensions: ['raku', 'p6', 'pm6'], monaco: 'raku', toolchains: ['raku'] },
  { id: 'sql', name: 'SQL', extensions: ['sql'], monaco: 'sql', toolchains: ['sqlite3'] },
  { id: 'shell', name: 'Shell', extensions: ['sh', 'bash', 'zsh', 'ksh'], monaco: 'shell', toolchains: ['bash'] },
  { id: 'fish', name: 'Fish', extensions: ['fish'], monaco: 'shell', toolchains: ['fish'] },
  { id: 'powershell', name: 'PowerShell', extensions: ['ps1', 'psm1', 'psd1'], monaco: 'powershell', toolchains: ['pwsh'] },
  { id: 'batch', name: 'Batch', extensions: ['bat', 'cmd'], monaco: 'bat', note: 'Runs with cmd.exe on Windows.' },
  { id: 'javascript', name: 'JavaScript', extensions: ['js', 'mjs', 'cjs', 'jsx'], monaco: 'javascript', toolchains: ['node'] },
  { id: 'typescript', name: 'TypeScript', extensions: ['ts', 'mts', 'cts', 'tsx'], monaco: 'typescript', toolchains: ['tsx', 'ts-node'] },
  { id: 'coffee', name: 'CoffeeScript', extensions: ['coffee', 'litcoffee'], monaco: 'coffeescript', toolchains: ['coffee'] },
  { id: 'elm', name: 'Elm', extensions: ['elm'], monaco: 'elm', toolchains: ['elm'] },
  { id: 'solidity', name: 'Solidity', extensions: ['sol'], monaco: 'solidity', toolchains: ['solc'] },
  { id: 'vala', name: 'Vala', extensions: ['vala', 'vapi'], monaco: 'vala', toolchains: ['valac'] },
  { id: 'haxe', name: 'Haxe', extensions: ['hx'], monaco: 'haxe', toolchains: ['haxe'] },
  { id: 'nix', name: 'Nix', extensions: ['nix'], monaco: 'nix', toolchains: ['nix-instantiate'] },
  { id: 'mojo', name: 'Mojo', extensions: ['mojo', '🔥'], monaco: 'python', toolchains: ['mojo'] },
  { id: 'ballerina', name: 'Ballerina', extensions: ['bal'], monaco: 'ballerina', toolchains: ['bal'] },
  // Hardware and shaders
  { id: 'verilog', name: 'Verilog', extensions: ['vh', 'vlog'], monaco: 'verilog', toolchains: ['iverilog'] },
  { id: 'systemverilog', name: 'SystemVerilog', extensions: ['sv', 'svh'], monaco: 'systemverilog', toolchains: ['iverilog'] },
  { id: 'vhdl', name: 'VHDL', extensions: ['vhd', 'vhdl'], monaco: 'vhdl', toolchains: ['ghdl'] },
  { id: 'glsl', name: 'GLSL', extensions: ['glsl', 'vert', 'frag', 'geom', 'comp'], monaco: 'glsl', toolchains: ['glslangValidator'] },
  { id: 'cuda', name: 'CUDA', extensions: ['cu', 'cuh'], monaco: 'cuda', toolchains: ['nvcc'] },
  { id: 'wat', name: 'WebAssembly Text', extensions: ['wat'], monaco: 'wat', toolchains: ['wat2wasm'] },
  // Build, config and document formats
  { id: 'cmake', name: 'CMake', extensions: [], filenames: ['CMakeLists.txt'], monaco: 'cmake', toolchains: ['cmake'] },
  { id: 'make', name: 'Makefile', extensions: [], filenames: ['Makefile', 'makefile', 'GNUmakefile'], monaco: 'makefile', toolchains: ['make'] },
  { id: 'dockerfile', name: 'Dockerfile', extensions: [], filenames: ['Dockerfile', 'Containerfile'], monaco: 'dockerfile', note: 'Editor support only; building images is done with docker build.' },
  { id: 'terraform', name: 'Terraform', extensions: ['tf', 'tfvars'], monaco: 'hcl', toolchains: ['terraform'] },
  { id: 'hcl', name: 'HCL', extensions: ['hcl'], monaco: 'hcl' },
  { id: 'protobuf', name: 'Protocol Buffers', extensions: ['proto'], monaco: 'protobuf', toolchains: ['protoc'] },
  { id: 'graphql', name: 'GraphQL', extensions: ['graphql', 'gql'], monaco: 'graphql' },
  { id: 'json', name: 'JSON', extensions: ['json', 'jsonc', 'geojson'], monaco: 'json' },
  { id: 'yaml', name: 'YAML', extensions: ['yaml', 'yml'], monaco: 'yaml' },
  { id: 'toml', name: 'TOML', extensions: ['toml'], monaco: 'ini' },
  { id: 'ini', name: 'INI', extensions: ['ini', 'conf', 'cfg', 'properties'], monaco: 'ini' },
  { id: 'xml', name: 'XML', extensions: ['xml', 'xsd', 'xsl', 'svg'], monaco: 'xml' },
  { id: 'html', name: 'HTML', extensions: ['html', 'htm', 'xhtml', 'vue', 'svelte'], monaco: 'html' },
  { id: 'css', name: 'CSS', extensions: ['css'], monaco: 'css' },
  { id: 'scss', name: 'SCSS', extensions: ['scss'], monaco: 'scss', toolchains: ['sass'] },
  { id: 'less', name: 'Less', extensions: ['less'], monaco: 'less', toolchains: ['lessc'] },
  { id: 'markdown', name: 'Markdown', extensions: ['md', 'mdx', 'markdown'], monaco: 'markdown' },
  { id: 'latex', name: 'LaTeX', extensions: ['tex', 'sty', 'cls'], monaco: 'latex', toolchains: ['pdflatex'] },
  { id: 'typst', name: 'Typst', extensions: ['typ'], monaco: 'typst', toolchains: ['typst'] },
  { id: 'awk', name: 'AWK', extensions: ['awk'], monaco: 'awk', toolchains: ['awk'] },
  { id: 'sed', name: 'Sed', extensions: ['sed'], monaco: 'sed', toolchains: ['sed'] },
  { id: 'smalltalk', name: 'Smalltalk', extensions: ['st'], monaco: 'st', toolchains: ['gst'] },
  { id: 'rexx', name: 'REXX', extensions: ['rexx', 'rex'], monaco: 'rexx', toolchains: ['rexx'] },
]

const byExtension = new Map<string, LanguageInfo>()
const byFilename = new Map<string, LanguageInfo>()

for (const language of LANGUAGES) {
  for (const extension of language.extensions) {
    const key = extension.toLowerCase()
    if (!byExtension.has(key)) byExtension.set(key, language)
  }
  for (const filename of language.filenames || []) {
    byFilename.set(filename.toLowerCase(), language)
  }
}

export function languageInfoForFile(name: string): LanguageInfo | undefined {
  const base = name.split(/[\\/]/).pop()?.toLowerCase() || ''
  const byName = byFilename.get(base)
  if (byName) return byName
  const dot = base.lastIndexOf('.')
  if (dot < 0) return undefined
  return byExtension.get(base.slice(dot + 1))
}

export function languageForFile(name: string): string {
  return languageInfoForFile(name)?.monaco || 'plaintext'
}

export function languageInfoById(id: string): LanguageInfo | undefined {
  return LANGUAGES.find(language => language.id === id)
}

export const SORTED_LANGUAGES = [...LANGUAGES].sort((left, right) =>
  left.name.localeCompare(right.name)
)
