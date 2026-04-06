import { NgModule } from "@angular/core";
import { CommonModule } from "@angular/common";
import { RouterModule, Routes } from "@angular/router";
import { ExamListComponent } from "./components/exam-list.component";
import { MessageService } from "primeng/api";
const routes: Routes = [{ path: "", component: ExamListComponent }];

@NgModule({
  imports: [CommonModule, RouterModule.forChild(routes), ExamListComponent],
  providers: [MessageService],
})
export class ExamListModule {}
