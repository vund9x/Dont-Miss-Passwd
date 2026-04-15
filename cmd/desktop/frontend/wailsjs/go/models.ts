export namespace main {
	
	export class Argon2Params {
	    timeCost: number;
	    memoryCost: number;
	    threads: number;
	    keyLength: number;
	    saltLength: number;
	
	    static createFrom(source: any = {}) {
	        return new Argon2Params(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.timeCost = source["timeCost"];
	        this.memoryCost = source["memoryCost"];
	        this.threads = source["threads"];
	        this.keyLength = source["keyLength"];
	        this.saltLength = source["saltLength"];
	    }
	}
	export class EncodeResult {
	    hash: string;
	    encoded: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new EncodeResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hash = source["hash"];
	        this.encoded = source["encoded"];
	        this.error = source["error"];
	    }
	}

}

