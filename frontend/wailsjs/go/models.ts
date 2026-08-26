export namespace updater {
	
	export class AppUpdateInfo {
	    current_version: string;
	    latest_version: string;
	    update_available: boolean;
	    release_notes: string;
	    asset_url: string;
	    asset_name: string;
	    asset_size: number;
	
	    static createFrom(source: any = {}) {
	        return new AppUpdateInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.current_version = source["current_version"];
	        this.latest_version = source["latest_version"];
	        this.update_available = source["update_available"];
	        this.release_notes = source["release_notes"];
	        this.asset_url = source["asset_url"];
	        this.asset_name = source["asset_name"];
	        this.asset_size = source["asset_size"];
	    }
	}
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

