import {
  ComponentFixture,
  TestBed,
  fakeAsync,
  tick,
} from "@angular/core/testing";
import { Router } from "@angular/router";
import { of, throwError } from "rxjs";

import { ExamListComponent } from "./exam-list.component";
import { QuestionService } from "../../../core/services/question-api.service";
import { ExamListModule } from "../exam-list.module";
import { RouterModule } from "@angular/router";
import { MessageService } from "primeng/api";
import { Question } from "../../../core/models/question.model";

const mockQuestions: Question[] = [
  {
    id: 1,
    number: 1,
    text: "Q1",
    choice1: "A",
    choice2: "B",
    choice3: "C",
    choice4: "D",
  },
  {
    id: 2,
    number: 2,
    text: "Q2",
    choice1: "A",
    choice2: "B",
    choice3: "C",
    choice4: "D",
  },
];

describe("ExamListComponent", () => {
  let component: ExamListComponent;
  let fixture: ComponentFixture<ExamListComponent>;
  let apiSpy: jasmine.SpyObj<QuestionService>;
  let routerSpy: jasmine.SpyObj<Router>;
  let messageSpy: jasmine.SpyObj<MessageService>;

  beforeEach(async () => {
    apiSpy = jasmine.createSpyObj("QuestionService", ["getAll", "delete"]);
    routerSpy = jasmine.createSpyObj("Router", ["navigate"]);
    messageSpy = jasmine.createSpyObj("MessageService", ["add"]);

    apiSpy.getAll.and.returnValue(of(mockQuestions));

    await TestBed.configureTestingModule({
      imports: [ExamListModule, RouterModule.forRoot([])],
      providers: [
        { provide: QuestionService, useValue: apiSpy },
        { provide: Router, useValue: routerSpy },
        { provide: MessageService, useValue: messageSpy },
      ],
    }).compileComponents();

    fixture = TestBed.createComponent(ExamListComponent);
    component = fixture.componentInstance;
    fixture.detectChanges();
  });

  it("should load questions on init", () => {
    expect(apiSpy.getAll).toHaveBeenCalled();
    expect(component.questions.length).toBe(2);
  });

  it("should navigate to /add when goToAdd is called", () => {
    component.goAdd();
    expect(routerSpy.navigate).toHaveBeenCalledWith(["/add"]);
  });

  it("should return correct choices array for a question", () => {
    const q = mockQuestions[0];
    expect(component.getChoices(q)).toEqual(["A", "B", "C", "D"]);
  });

  it("should reload questions after delete", fakeAsync(() => {
    apiSpy.delete.and.returnValue(of(undefined));
    apiSpy.getAll.and.returnValue(of([mockQuestions[1]]));

    component.delete(1);
    tick(300);

    expect(apiSpy.delete).toHaveBeenCalledWith(1);
    expect(apiSpy.getAll).toHaveBeenCalledTimes(2);
    expect(component.questions.length).toBe(1);
  }));

  it("should show error toast on delete error", fakeAsync(() => {
    apiSpy.delete.and.returnValue(throwError(() => new Error("fail")));
    component.delete(1);
    tick(300);
    expect(messageSpy.add).toHaveBeenCalledWith(
      jasmine.objectContaining({
        severity: "error",
        detail: "ลบข้อสอบไม่สำเร็จ",
      }),
    );
  }));
});
