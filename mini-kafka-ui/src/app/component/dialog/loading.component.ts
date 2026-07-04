import { Dialog } from "primeng/dialog";
import { ProgressSpinnerModule } from 'primeng/progressspinner';
import { Component,input } from "@angular/core";

@Component({
    selector:"loading",
    templateUrl:"./loading.component.html",
    styleUrl:"./loading.component.scss",
    imports:[Dialog, ProgressSpinnerModule]
})
export class Loading{
    loading = input<boolean>(false);
}