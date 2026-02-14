export namespace models {
	
	export class AppSettings {
	    language: string;
	    theme: string;
	    fontSize: number;
	    fontFamily: string;
	    defaultPort: number;
	    defaultTimeout: number;
	    keepAlive: number;
	    sessionLogging: boolean;
	    logDirectory: string;
	    confirmOnDelete: boolean;
	
	    static createFrom(source: any = {}) {
	        return new AppSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.language = source["language"];
	        this.theme = source["theme"];
	        this.fontSize = source["fontSize"];
	        this.fontFamily = source["fontFamily"];
	        this.defaultPort = source["defaultPort"];
	        this.defaultTimeout = source["defaultTimeout"];
	        this.keepAlive = source["keepAlive"];
	        this.sessionLogging = source["sessionLogging"];
	        this.logDirectory = source["logDirectory"];
	        this.confirmOnDelete = source["confirmOnDelete"];
	    }
	}
	export class FileInfo {
	    name: string;
	    path: string;
	    size: number;
	    isDir: boolean;
	    permissions: string;
	    modTime: string;
	    owner: string;
	
	    static createFrom(source: any = {}) {
	        return new FileInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.size = source["size"];
	        this.isDir = source["isDir"];
	        this.permissions = source["permissions"];
	        this.modTime = source["modTime"];
	        this.owner = source["owner"];
	    }
	}
	export class ServerConnection {
	    id: string;
	    name: string;
	    host: string;
	    port: number;
	    username: string;
	    authType: string;
	    password?: string;
	    keyPath?: string;
	    keyPassphrase?: string;
	    group?: string;
	    tags?: string[];
	    color?: string;
	    notes?: string;
	    keepAliveInterval?: number;
	    connectionTimeout?: number;
	    createdAt: string;
	    updatedAt: string;
	    lastConnectedAt?: string;
	
	    static createFrom(source: any = {}) {
	        return new ServerConnection(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.host = source["host"];
	        this.port = source["port"];
	        this.username = source["username"];
	        this.authType = source["authType"];
	        this.password = source["password"];
	        this.keyPath = source["keyPath"];
	        this.keyPassphrase = source["keyPassphrase"];
	        this.group = source["group"];
	        this.tags = source["tags"];
	        this.color = source["color"];
	        this.notes = source["notes"];
	        this.keepAliveInterval = source["keepAliveInterval"];
	        this.connectionTimeout = source["connectionTimeout"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	        this.lastConnectedAt = source["lastConnectedAt"];
	    }
	}

}

