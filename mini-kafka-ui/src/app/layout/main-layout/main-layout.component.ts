import { InsertFile } from "../../component/upload-form/upload-form.component";
import { Component, ViewChild } from "@angular/core";
import { ImgCont } from "../../component/img-container/img-container.component";
import { Loading } from "../../component/dialog/loading.component";
import { Preview } from "../../component/img-dialog/preview.component";



@Component({
    selector:'main-layout',
    templateUrl: './main-layout.component.html',
    styleUrl: './main-layout.component.scss',
    imports:[InsertFile, ImgCont, Loading, Preview]
})
export class MainLayout{
    @ViewChild(ImgCont) imgCont!: ImgCont;

    loading = false;
    loadingStatus : boolean[] = [false,false]
    preview = false
    imgUrl = ""

    showLoading(idx : number ) {
        this.loadingStatus[idx] = true;
        this.loading = true;
    }

    hideLoading(idx: number) {
        this.loadingStatus[idx] = false;

        if (!this.loadingStatus[0] && !this.loadingStatus[1]) {
            this.loading = false;
        }
    }

    showPreview(imgUrl: string){
        this.imgUrl = imgUrl;
        this.preview = true;
    }

    reload(){
        this.imgCont.reload();
    }
}