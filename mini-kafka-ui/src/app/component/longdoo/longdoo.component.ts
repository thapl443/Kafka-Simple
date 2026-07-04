import { Component } from '@angular/core';
import { ButtonModule } from 'primeng/button';

@Component({
    selector: 'button-demo',
    templateUrl: './longdoo.component.html',
    imports: [ButtonModule]
})
export class ButtonDemo {
    test() {
        alert('ใช้ได้ละ')
    }
}