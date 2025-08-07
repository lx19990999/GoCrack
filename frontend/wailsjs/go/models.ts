export namespace main {
	
	export class WindowSize {
	    width: number;
	    height: number;
	
	    static createFrom(source: any = {}) {
	        return new WindowSize(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.width = source["width"];
	        this.height = source["height"];
	    }
	}
	export class Config {
	    theme: string;
	    language: string;
	    recentTools: string[];
	    favoriteTools: string[];
	    toolSettings: Record<string, any>;
	    windowSize: WindowSize;
	    customShortcuts: Record<string, string>;
	
	    static createFrom(source: any = {}) {
	        return new Config(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.theme = source["theme"];
	        this.language = source["language"];
	        this.recentTools = source["recentTools"];
	        this.favoriteTools = source["favoriteTools"];
	        this.toolSettings = source["toolSettings"];
	        this.windowSize = this.convertValues(source["windowSize"], WindowSize);
	        this.customShortcuts = source["customShortcuts"];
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
	export class Difference {
	    lineNumber: number;
	    text1: string;
	    text2: string;
	
	    static createFrom(source: any = {}) {
	        return new Difference(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.lineNumber = source["lineNumber"];
	        this.text1 = source["text1"];
	        this.text2 = source["text2"];
	    }
	}
	export class JWTInfo {
	    header: Record<string, any>;
	    payload: Record<string, any>;
	    signature: string;
	
	    static createFrom(source: any = {}) {
	        return new JWTInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.header = source["header"];
	        this.payload = source["payload"];
	        this.signature = source["signature"];
	    }
	}
	export class RGBColor {
	    r: number;
	    g: number;
	    b: number;
	
	    static createFrom(source: any = {}) {
	        return new RGBColor(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.r = source["r"];
	        this.g = source["g"];
	        this.b = source["b"];
	    }
	}
	export class TimestampInfo {
	    timestamp: number;
	    formatted: string;
	
	    static createFrom(source: any = {}) {
	        return new TimestampInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.timestamp = source["timestamp"];
	        this.formatted = source["formatted"];
	    }
	}

}

