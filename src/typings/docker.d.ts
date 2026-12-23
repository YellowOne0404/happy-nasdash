declare namespace Docker {


    interface State {
        actionMenuBar: string | 'container'
        containerList:Info[]
    }

    

}

declare namespace Docker.Container {
    interface Port {
        ip: string;
        privatePort: number;
        publicPort: number;
        type: "tcp" | "udp" | "sctp"
    }
    
    interface Info {
        id :string
        name: string;
        image: string;
        imageID?: string;
        command?: string;
        createTime: string;
        ports: Port[];
        state: string;
        status: string;
    }

    interface ExecSwitchActionReq {
        id :string
        action:boolean
    }

    interface LogsResp {
        logs: string
    }

    interface InspectInfo {
        id: string;
        name: string;
        image: string;
        imageID: string;
        state: string;
        createTime: string;
        command: string;
        restartPolicy: string;
        networkMode: string;
        ports: Port[];
        env: string[];
        mounts: string[];
    }

    interface RemoveReq {
        id: string
        force: boolean
    }

    interface CreateReq {
        name: string
        image: string
        ports: string[]
        envs: string[]
        volumes: string[]
        restartPolicy: string
        networkMode: string
    }

    interface Stats {
        cpuPercent: number;
        memory: number;
        cache: number;
        ioRead: number;
        ioWrite: number;
        networkRX: number;
        networkTX: number;
        shotTime?: string; // 时间戳字符串
        runStatus:string
        errorMessage:string
    }
    
    

}

declare namespace Docker.Image {
    interface Info {
        id: string
        tags: string[]
        size: number
        createTime: string
    }
}

