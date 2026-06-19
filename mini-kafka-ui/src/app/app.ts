import { Component, signal } from '@angular/core';
import { RouterOutlet } from '@angular/router';
import { ButtonDemo } from './component/longdoo/longdoo.component';
import { InsertFile } from './component/upload-form/upload-form.component';


@Component({
  selector: 'app-root',
  imports: [RouterOutlet],
  templateUrl: './app.html',
  styleUrl: './app.css'
})
export class App {
  protected readonly title = signal('mini-kafka-ui');
  ngOnInit(): void{
    localStorage.setItem("UID","bb97de7b-9023-46fb-b535-ccffeaa0a593")
  }
}
