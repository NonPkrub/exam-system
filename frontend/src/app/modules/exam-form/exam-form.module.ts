import { NgModule } from "@angular/core";
import { CommonModule } from "@angular/common";
import { ReactiveFormsModule } from "@angular/forms";
import { RouterModule, Routes } from "@angular/router";
import { ExamFormComponent } from "./components/exam-form.component";
import { MessageService } from "primeng/api";

const routes: Routes = [{ path: "", component: ExamFormComponent }];

@NgModule({
  imports: [
    CommonModule,
    ReactiveFormsModule,
    RouterModule.forChild(routes),
    ExamFormComponent,
  ],
  providers: [MessageService],
})
export class ExamFormModule {}
