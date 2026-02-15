package main

import (
	"log"
	"math-arif/internal/handlers"
	"net/http"
	"text/template"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/math", handlers.GetMath)

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		tmpl := `
<!DOCTYPE html>
<html lang="ru">
<head>
    <meta charset="UTF-8">
    <title>Математика в уме</title>
    <style>
        body {
            font-family: -apple-system, BlinkMacSystemFont, sans-serif;
            display: flex;
            flex-direction: column;
            align-items: center;
            padding: 40px;
            background: #f9f9f9;
        }
        .exercise {
            font-size: 28px;
            margin: 20px 0;
            min-height: 40px;
            font-weight: bold;
        }
        input {
            padding: 10px 16px;
            font-size: 20px;
            border: 2px solid #ccc;
            border-radius: 8px;
            width: 120px;
            text-align: center;
        }
        button {
            margin-top: 20px;
            padding: 10px 24px;
            font-size: 18px;
            background: #4a6cf7;
            color: white;
            border: none;
            border-radius: 8px;
            cursor: pointer;
        }
        button:hover { background: #3a5bf5; }
        .feedback {
            margin-top: 16px;
            font-size: 20px;
            font-weight: bold;
        }
        .correct { color: #2e8b57; }
        .incorrect { color: #dc3545; }
    </style>
</head>
<body>
    <h1>🧠 Тренируй арифметику</h1>
    <div class="exercise" id="exercise">Загрузка...</div>
    <input type="number" id="answer" placeholder="?" autofocus />
    <br>
    <button onclick="checkAnswer()">Проверить</button>
    <button onclick="loadExercise()">Новый пример</button>
    <div class="feedback" id="feedback"></div>

    <script>
        let currentResult = null;

        async function loadExercise() {
            const res = await fetch('/math');
            const data = await res.json();
            document.getElementById('exercise').textContent = data.expression;
            currentResult = data.result;
            document.getElementById('answer').value = '';
            document.getElementById('feedback').textContent = '';
            document.getElementById('answer').focus();
        }

        function checkAnswer() {
            const userAnswer = parseInt(document.getElementById('answer').value);
            const feedbackEl = document.getElementById('feedback');
            if (isNaN(userAnswer)) {
                feedbackEl.textContent = 'Введите число';
                feedbackEl.className = 'feedback incorrect';
                return;
            }
            if (userAnswer === currentResult) {
                feedbackEl.textContent = '✅ Верно!';
                feedbackEl.className = 'feedback correct';
            } else {
                feedbackEl.textContent = '❌ Неверно. Правильный ответ: ' + currentResult;
                feedbackEl.className = 'feedback incorrect';
            }
        }

        // Загружаем первый пример
        loadExercise();

        // Enter → проверить
        document.getElementById('answer').addEventListener('keypress', (e) => {
            if (e.key === 'Enter') checkAnswer();
        });
    </script>
</body>
</html>`
		t := template.Must(template.New("index").Parse(tmpl))
		t.Execute(w, nil)
	})

	// Запуск сервера
	log.Println("Сервер запущен на http://localhost:8080")

	log.Fatal(http.ListenAndServe(":8080", mux))

}
