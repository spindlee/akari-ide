export namespace main {
	
	export class Diagnostic {
	    path: string;
	    line: number;
	    column: number;
	    severity: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new Diagnostic(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.line = source["line"];
	        this.column = source["column"];
	        this.severity = source["severity"];
	        this.message = source["message"];
	    }
	}
	export class BuildResult {
	    language: string;
	    command: string;
	    exitCode: number;
	    output: string;
	    diagnostics: Diagnostic[];
	    durationMs: number;
	
	    static createFrom(source: any = {}) {
	        return new BuildResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.language = source["language"];
	        this.command = source["command"];
	        this.exitCode = source["exitCode"];
	        this.output = source["output"];
	        this.diagnostics = this.convertValues(source["diagnostics"], Diagnostic);
	        this.durationMs = source["durationMs"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class Extension {
	    id: string;
	    name: string;
	    version: string;
	    description: string;
	    enabled: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Extension(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.version = source["version"];
	        this.description = source["description"];
	        this.enabled = source["enabled"];
	    }
	}
	export class FileEntry {
	    name: string;
	    path: string;
	    isDir: boolean;
	    size: number;
	
	    static createFrom(source: any = {}) {
	        return new FileEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.isDir = source["isDir"];
	        this.size = source["size"];
	    }
	}
	export class GitFile {
	    path: string;
	    status: string;
	
	    static createFrom(source: any = {}) {
	        return new GitFile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.status = source["status"];
	    }
	}
	export class GitState {
	    root: string;
	    branch: string;
	    files: GitFile[];
	
	    static createFrom(source: any = {}) {
	        return new GitState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.root = source["root"];
	        this.branch = source["branch"];
	        this.files = this.convertValues(source["files"], GitFile);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Language {
	    id: string;
	    name: string;
	    extensions: string[];
	    filenames: string[];
	    monaco: string;
	    toolchains: string[];
	    build: string;
	    run: string;
	    note: string;
	    engine: string;
	
	    static createFrom(source: any = {}) {
	        return new Language(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.extensions = source["extensions"];
	        this.filenames = source["filenames"];
	        this.monaco = source["monaco"];
	        this.toolchains = source["toolchains"];
	        this.build = source["build"];
	        this.run = source["run"];
	        this.note = source["note"];
	        this.engine = source["engine"];
	    }
	}
	export class SearchMatch {
	    path: string;
	    line: number;
	    content: string;
	
	    static createFrom(source: any = {}) {
	        return new SearchMatch(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.line = source["line"];
	        this.content = source["content"];
	    }
	}
	export class UserSettings {
	    theme: string;
	    fontSize: number;
	    wordWrap: boolean;
	    minimap: boolean;
	    autoSave: boolean;
	    extensions: Record<string, boolean>;
	
	    static createFrom(source: any = {}) {
	        return new UserSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.theme = source["theme"];
	        this.fontSize = source["fontSize"];
	        this.wordWrap = source["wordWrap"];
	        this.minimap = source["minimap"];
	        this.autoSave = source["autoSave"];
	        this.extensions = source["extensions"];
	    }
	}

}

