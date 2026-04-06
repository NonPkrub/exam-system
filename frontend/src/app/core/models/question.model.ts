export interface Question {
  id: number;
  number: number;
  text: string;
  choice1: string;
  choice2: string;
  choice3: string;
  choice4: string;
}

export interface CreateQuestionDto {
  text: string;
  choice1: string;
  choice2: string;
  choice3: string;
  choice4: string;
}
