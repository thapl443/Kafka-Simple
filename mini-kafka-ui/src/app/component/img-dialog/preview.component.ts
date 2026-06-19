import { Component, input, output } from "@angular/core";
import { DialogModule } from "primeng/dialog";
@Component({
    selector:'preview-dialog',
    templateUrl:'./preview.component.html',
    styleUrl:'./preview.component.scss',
    imports: [DialogModule]
})
export class Preview{
    preview = input<boolean>(false);
    imgUrl = input<string>("")

    previewChange = output<boolean>();

    close() {
        this.previewChange.emit(false);
    }
}