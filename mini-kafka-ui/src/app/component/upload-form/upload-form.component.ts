import { Component, output } from "@angular/core";
import { ButtonModule } from "primeng/button";
import { FileUploadModule } from "primeng/fileupload";
import { MessageService } from "primeng/api";
import { FileUploadHandlerEvent } from 'primeng/fileupload';
import { ApiService } from "../../injection/api";

const BASE_URL = 'http://127.0.0.1:8083'

interface UploadEvent {
    userId: string;
    fileName: string;
    contentType: string;
}

interface presignRequest {
    url: string;
    objectKey: string;
}

interface checkRequest {
    userId: string;
    objectKey: string;
}

interface normalRes {
    message: string;
}


interface Res<T> {
    timestamp: string;
    status: string;
    data: T;
}

async function sleep(ms: number): Promise<void> {
    return new Promise((resolve) => setTimeout(resolve, ms));
}

@Component({
    selector: 'f-insert',
    templateUrl: './upload-form.component.html',
    styleUrl: './upload-form.component.scss',
    imports: [ButtonModule, FileUploadModule]
})
export class InsertFile {
    loadingStart = output<void>();
    loadingEnd = output<void>();
    reloadData = output<void>();
    constructor(private api: ApiService) { }
    onUpload(event: FileUploadHandlerEvent, fu: any) {
        this.loadingStart.emit();
        const file = event.files[0];
        const formData = new FormData();
        formData.append('image', file);
        const UID: string = localStorage.getItem("UID") ?? "unknow"
        const payload: UploadEvent = {
            userId: UID,
            fileName: file.name,
            contentType: file.type,
        };

        console.log("Presigned init ...")
        this.api.post<Res<presignRequest>>('http://127.0.0.1:8083/api/v1/img/presign', payload)
            .subscribe(
                {
                    next: (res) => {
                        console.log("Putting img ...")
                        this.api.put<unknown>(res.data.url, file).subscribe(
                            {
                                next: () => {
                                    const checkPayload: checkRequest = {
                                        userId: UID,
                                        objectKey: res.data.objectKey
                                    }

                                    console.log("checkPayload ===> ", checkPayload)
                                    console.log("objectKey ===> ", res.data.objectKey)
                                    this.api.put<Res<normalRes>>('http://127.0.0.1:8083/api/v1/img/uploaded', checkPayload).subscribe({
                                        next: (final) => {
                                            console.log(final.data.message)
                                            console.log("waiting ...")
                                            this.reloadData.emit();
                                            this.loadingEnd.emit();
                                            fu.clear(); 
                                        },
                                        error: (err) => {
                                            console.log(err)
                                            this.loadingEnd.emit();
                                        }
                                    })
                                },
                                error: (err) => {
                                    const checkPayload: checkRequest = {
                                        userId: UID,
                                        objectKey: res.data.objectKey
                                    }

                                    console.log("checkPayload ===> ", checkPayload)
                                    console.log("objectKey ===> ", res.data.objectKey)
                                    this.api.put<Res<normalRes>>('http://127.0.0.1:8083/api/v1/img/failStorage', checkPayload).subscribe({
                                        next: (final) => {
                                            console.log(final.data.message)
                                            console.log("waiting ...")
                                            this.reloadData.emit();
                                            this.loadingEnd.emit();
                                            fu.clear(); 
                                        },
                                        error: (err) => {
                                            console.log(err)
                                            this.loadingEnd.emit();
                                        }
                                    })
                                }
                            }
                        )
                    },
                    error: (err) => {
                        console.error('API error:', err);
                        this.loadingEnd.emit();
                    }
                }
            )
    }
}