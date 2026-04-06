import { Component } from "@angular/core";
import { CommonModule } from "@angular/common";
import {
  ReactiveFormsModule,
  FormBuilder,
  FormGroup,
  Validators,
} from "@angular/forms";
import { MessageService } from "primeng/api";
import { Router } from "@angular/router";
import { QuestionService } from "../../../core/services/question-api.service";

@Component({
  selector: "app-exam-form",
  standalone: true,
  imports: [CommonModule, ReactiveFormsModule],
  templateUrl: "./exam-form.component.html",
})
export class ExamFormComponent {
  form: FormGroup;
  submitting = false;

  constructor(
    private fb: FormBuilder,
    private api: QuestionService,
    private router: Router,
    private messageService: MessageService,
  ) {
    this.form = this.fb.group({
      text: ["", Validators.required],
      choice1: ["", Validators.required],
      choice2: ["", Validators.required],
      choice3: ["", Validators.required],
      choice4: ["", Validators.required],
    });
  }

  isInvalid(field: string): boolean {
    const c = this.form.get(field);
    return !!(c?.invalid && c?.touched);
  }

  choicesInvalid(): boolean {
    return ["choice1", "choice2", "choice3", "choice4"].some((f) =>
      this.isInvalid(f),
    );
  }

  onSave(): void {
    this.form.markAllAsTouched();
    if (this.form.invalid) return;
    this.submitting = true;
    this.api.create(this.form.value).subscribe({
      next: () => {
        this.submitting = false;
        this.messageService.add({
          severity: "success",
          summary: "สำเร็จ",
          detail: "บันทึกข้อสอบสำเร็จ",
        });
        setTimeout(() => this.router.navigate(["/"]), 2000);
      },
      error: () => {
        this.submitting = false;
        this.messageService.add({
          severity: "error",
          summary: "เกิดข้อผิดพลาด",
          detail: "บันทึกไม่สำเร็จ กรุณาลองใหม่",
        });
      },
    });
  }

  onCancel(): void {
    this.router.navigate(["/"]);
  }
}
