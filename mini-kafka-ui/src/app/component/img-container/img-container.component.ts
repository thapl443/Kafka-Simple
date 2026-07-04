import { Component,output, AfterViewInit } from "@angular/core";
import { ApiService } from "../../injection/api";
import { NgStyle } from "@angular/common";
import { interval, Subscription, switchMap } from "rxjs";


interface URLsdata{
    URLs: string[]
}

interface URLdata{
    url: string
}

interface metaData{
    id: string;
    name: string;
    status: string;
    createdAt: Date;
    lastUpdate: Date;
}

interface Res<T>{
    timestamp: string;
    status: string;
    data: T;
}

interface PreviewRequest{
    userId: string;
    objectId: string;
    objectName: string;
}

interface failRetry{
    status: string;
    lastUpdate: Date;
}




async function sleep(ms: number): Promise<void> {
    return new Promise((resolve) => setTimeout(resolve, ms));
}



@Component({
    selector:'img-container',
    templateUrl:'./img-container.component.html',
    styleUrl:'./img-container.component.scss',
    imports:[NgStyle]
})
export class ImgCont implements AfterViewInit{
    loadingStart = output<void>();
    loadingEnd = output<void>();
    previewImage = output<string>();
    ImgMetaDatas: metaData[] = [];

    constructor(private api: ApiService) {}

    getData(){
        const UID = localStorage.getItem('UID')??"unknow"
        this.api.get<Res<metaData[]>>('http://127.0.0.1:8083/api/v1/img/meta/'+UID).subscribe(
            {
                next: (res)=>{
                    this.ImgMetaDatas = res.data;
                    console.log(res)
                    this.loadingEnd.emit();
                },
                error: (err)=>{
                    console.log(err)
                    this.loadingEnd.emit();
                }
            }
        )
    }
    ngAfterViewInit(){
        this.loadingStart.emit();
        this.getData();
    }

    reload() {
        this.loadingStart.emit();
        this.getData();
        console.log("Reloaded")
    }

    reloadFail(id: string, name: string){
        this.loadingStart.emit();
        const UID = localStorage.getItem('UID')??"unknow"
        const payload: PreviewRequest={
            userId: UID,
            objectId:id,
            objectName: name,
        }
        this.api.put<Res<failRetry>>('http://127.0.0.1:8083/api/v1/img/failRetry', payload).subscribe(
            {
                next: (res)=>{
                    this.ImgMetaDatas.forEach((IMD)=>{
                        if (IMD.id === id){
                            IMD.status = res.data.status
                            IMD.lastUpdate = res.data.lastUpdate
                        }
                    })
                    this.loadingEnd.emit();
                },
                error: (err)=>{
                    console.log(err)
                    this.loadingEnd.emit();
                }
            }
        )
        console.log("Reloaded")
    }

    onPreview(id: string, name: string){
        this.loadingStart.emit();
        console.log("preview loading ...")
        const uid = localStorage.getItem('UID')?? "unknow"
        const payload: PreviewRequest = {
            userId: uid,
            objectId: id,
            objectName: name,
        }
        this.api.post<Res<URLdata>>('http://127.0.0.1:8083/api/v1/img/preview', payload).subscribe(
            {
                next: (res)=>{
                    this.loadingEnd.emit();
                    this.previewImage.emit(res.data.url);
                },
                error:(err)=>{
                    this.loadingEnd.emit();
                    console.log(err)
                }
            }
        )
    }
}