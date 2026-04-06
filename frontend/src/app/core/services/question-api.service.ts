import { Injectable } from "@angular/core";
import { HttpClient } from "@angular/common/http";
import { Observable } from "rxjs";

export interface Question {
  id: number;
  number: number;
  text: string;
  choice1: string;
  choice2: string;
  choice3: string;
  choice4: string;
}

@Injectable({ providedIn: "root" })
export class QuestionService {
  private readonly api = "/api/questions";

  constructor(private http: HttpClient) {}

  getAll(): Observable<Question[]> {
    return this.http.get<Question[]>(this.api);
  }

  create(q: Omit<Question, "id" | "number">): Observable<Question> {
    return this.http.post<Question>(this.api, q);
  }

  delete(id: number): Observable<void> {
    return this.http.delete<void>(`${this.api}/${id}`);
  }
}
