import { TestBed } from "@angular/core/testing";
import {
  HttpTestingController,
  provideHttpClientTesting,
} from "@angular/common/http/testing";
import { provideHttpClient } from "@angular/common/http";
import { QuestionService } from "./question-api.service";
import { Question, CreateQuestionDto } from "../models/question.model";

describe("QuestionApiService", () => {
  let service: QuestionService;
  let httpMock: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        QuestionService,
      ],
    });
    service = TestBed.inject(QuestionService);
    httpMock = TestBed.inject(HttpTestingController);
  });

  afterEach(() => httpMock.verify());

  it("should fetch all questions", () => {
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
    ];

    service.getAll().subscribe((q) => expect(q).toEqual(mockQuestions));

    const req = httpMock.expectOne("/api/questions");
    expect(req.request.method).toBe("GET");
    req.flush(mockQuestions);
  });

  it("should create a question", () => {
    const dto: CreateQuestionDto = {
      text: "New Q",
      choice1: "A",
      choice2: "B",
      choice3: "C",
      choice4: "D",
    };
    const created: Question = { id: 2, number: 2, ...dto };

    service.create(dto).subscribe((q) => expect(q).toEqual(created));

    const req = httpMock.expectOne("/api/questions");
    expect(req.request.method).toBe("POST");
    expect(req.request.body).toEqual(dto);
    req.flush(created);
  });

  it("should delete a question by id", () => {
    service.delete(1).subscribe((res) => expect(res).toBeNull());

    const req = httpMock.expectOne("/api/questions/1");
    expect(req.request.method).toBe("DELETE");
    req.flush(null);
  });
});
