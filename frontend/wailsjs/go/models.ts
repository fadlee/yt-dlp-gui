export namespace updater {
	
	export class BinaryInfo {
	    ytDlpVersion: string;
	    ffmpegVersion: string;
	    binDir: string;
	
	    static createFrom(source: any = {}) {
	        return new BinaryInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ytDlpVersion = source["ytDlpVersion"];
	        this.ffmpegVersion = source["ffmpegVersion"];
	        this.binDir = source["binDir"];
	    }
	}

}

