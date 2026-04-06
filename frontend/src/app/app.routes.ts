import { Routes } from "@angular/router";

export const routes: Routes = [
  {
    path: "",
    loadChildren: () =>
      import("./modules/exam-list/exam-list.module").then(
        (m) => m.ExamListModule,
      ),
  },
  {
    path: "add",
    loadChildren: () =>
      import("./modules/exam-form/exam-form.module").then(
        (m) => m.ExamFormModule,
      ),
  },
  { path: "**", redirectTo: "" },
];
