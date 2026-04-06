import {
  ComponentFixture,
  TestBed,
  fakeAsync,
  tick,
} from "@angular/core/testing";
import { Router } from "@angular/router";
import { of, throwError } from "rxjs";

import { ExamFormComponent } from "./exam-form.component";
import { ExamFormModule } from "../exam-form.module";
import { QuestionService } from "../../../core/services/question-api.service";
import { RouterModule } from "@angular/router";
import { MessageService } from "primeng/api";
import { Question } from "../../../core/models/question.model";

const mockCreated: Question = {
  id: 1,
  number: 1,
  text: "Q?",
  choice1: "A",
  choice2: "B",
  choice3: "C",
  choice4: "D",
};

describe("ExamFormComponent", () => {
  let component: ExamFormComponent;
  let fixture: ComponentFixture<ExamFormComponent>;
  let apiSpy: jasmine.SpyObj<QuestionService>;
  let routerSpy: jasmine.SpyObj<Router>;
  let messageSpy: jasmine.SpyObj<MessageService>;

  beforeEach(async () => {
    apiSpy = jasmine.createSpyObj("QuestionService", ["create"]);
    routerSpy = jasmine.createSpyObj("Router", ["navigate"]);
    messageSpy = jasmine.createSpyObj("MessageService", ["add"]);

    await TestBed.configureTestingModule({
      imports: [ExamFormModule, RouterModule.forRoot([])],
      providers: [
        { provide: QuestionService, useValue: apiSpy },
        { provide: Router, useValue: routerSpy },
        { provide: MessageService, useValue: messageSpy },
      ],
    }).compileComponents();

    fixture = TestBed.createComponent(ExamFormComponent);
    component = fixture.componentInstance;
    fixture.detectChanges();
  });

  it("should create the form with 5 controls", () => {
    expect(component.form.contains("text")).toBeTrue();
    expect(component.form.contains("choice1")).toBeTrue();
    expect(component.form.contains("choice4")).toBeTrue();
  });

  it("should be invalid when form is empty", () => {
    expect(component.form.invalid).toBeTrue();
  });

  it("should be valid when all fields are filled", () => {
    component.form.setValue({
      text: "Q?",
      choice1: "A",
      choice2: "B",
      choice3: "C",
      choice4: "D",
    });
    expect(component.form.valid).toBeTrue();
  });

  it("should not call api if form is invalid", () => {
    component.onSave();
    expect(apiSpy.create).not.toHaveBeenCalled();
  });

  it("should call api and navigate on save success", fakeAsync(() => {
    component.form.setValue({
      text: "Q?",
      choice1: "A",
      choice2: "B",
      choice3: "C",
      choice4: "D",
    });
    apiSpy.create.and.returnValue(of(mockCreated));

    component.onSave();
    tick(2000); // wait for setTimeout navigation

    expect(apiSpy.create).toHaveBeenCalled();
    expect(messageSpy.add).toHaveBeenCalledWith(
      jasmine.objectContaining({
        severity: "success",
        detail: "บันทึกข้อสอบสำเร็จ",
      }),
    );
    expect(routerSpy.navigate).toHaveBeenCalledWith(["/"]);
  }));

  it("should show error toast on save failure", () => {
    component.form.setValue({
      text: "Q?",
      choice1: "A",
      choice2: "B",
      choice3: "C",
      choice4: "D",
    });
    apiSpy.create.and.returnValue(throwError(() => new Error("fail")));

    component.onSave();

    expect(messageSpy.add).toHaveBeenCalledWith(
      jasmine.objectContaining({
        severity: "error",
        detail: "บันทึกไม่สำเร็จ กรุณาลองใหม่",
      }),
    );
  });

  it("should navigate to / on cancel", () => {
    component.onCancel();
    expect(routerSpy.navigate).toHaveBeenCalledWith(["/"]);
  });
});
