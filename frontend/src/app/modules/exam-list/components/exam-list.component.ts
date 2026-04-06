import { Component, OnInit, ChangeDetectorRef, inject } from "@angular/core";
import { CommonModule } from "@angular/common";
import { Router } from "@angular/router";
import { MessageService } from "primeng/api";
import { QuestionService } from "../../../core/services/question-api.service";
import { Question } from "../../../core/models/question.model";

@Component({
  selector: "app-exam-list",
  standalone: true,
  imports: [CommonModule],
  templateUrl: "./exam-list.component.html",
})
export class ExamListComponent implements OnInit {
  private cdr = inject(ChangeDetectorRef);
  private messageService = inject(MessageService);
  questions: Question[] = [];
  loading = false;
  error = "";
  picked: Record<number, number> = {};

  constructor(
    private api: QuestionService,
    private router: Router,
  ) {}

  ngOnInit(): void {
    this.load();
  }

  load(): void {
    this.loading = true;
    this.error = "";
    this.api.getAll().subscribe({
      next: (data) => {
        this.questions = data;
        this.loading = false;
        this.cdr.detectChanges();
      },
      error: (err) => {
        this.error = "ไม่สามารถเชื่อมต่อกับเซิร์ฟเวอร์ได้";
        this.loading = false;
        this.cdr.detectChanges();
      },
    });
  }

  pick(id: number, idx: number): void {
    this.picked[id] = idx;
  }

  delete(id: number): void {
    const card = document.getElementById("qc-" + id);
    if (card) card.classList.add("removing");

    setTimeout(() => {
      this.api.delete(id).subscribe({
        next: () => {
          this.load();
          this.toast("ลบข้อสอบสำเร็จ", "g");
        },
        error: () => {
          this.messageService.add({
            severity: "error",
            summary: "เกิดข้อผิดพลาด",
            detail: "ลบข้อสอบไม่สำเร็จ",
          });
          if (card) card.classList.remove("removing");
        },
      });
    }, 300);
  }

  goAdd(): void {
    this.router.navigate(["/add"]);
  }

  toast(msg: string, type: "g" | "r"): void {
    const w = document.getElementById("toasts");
    if (!w) return;
    const el = document.createElement("div");
    el.className = "toast";
    el.innerHTML = `<span class="tdot ${type}"></span>${msg}`;
    w.appendChild(el);
    setTimeout(() => {
      el.classList.add("out");
      setTimeout(() => el.remove(), 200);
    }, 2200);
  }

  getChoices(q: Question): string[] {
    return [q.choice1, q.choice2, q.choice3, q.choice4];
  }
}
