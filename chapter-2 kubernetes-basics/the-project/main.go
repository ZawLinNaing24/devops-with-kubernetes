package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"time"
	"strconv"
)
const (
	imageDir  = "/usr/src/app/files"
	imagePath = "/usr/src/app/files/image.jpg"
)

type Todo struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
	Done bool   `json:"done"` 
}

func getBackendURL() string {
	if url := os.Getenv("BACKEND_URL"); url != "" {
		return url
	}
	return "http://todo-backend-svc:5000"
}

func getImageURL() string {
    if url := os.Getenv("IMAGE_URL"); url != "" {
        return url
    }
    return "https://picsum.photos/1200" // Fallback default
}

func fetchAndCacheImage() error {
	_ = os.MkdirAll(imageDir, 0755)

	info, err := os.Stat(imagePath)

	// ၁။ ဖိုင်ရှိပြီးသားဖြစ်ပြီး ၁၀ မိနစ် မပြည့်သေးပါက API ထပ်မခေါ်ဘဲ ရှိပြီးသားကို သုံးမည်
	if err == nil {
		if time.Since(info.ModTime()) < 10*time.Minute {
			return nil
		}
	}

	// ၂။ ဖိုင်မရှိသေးပါက (သို့) ၁၀ မိနစ်ကျော်သွားပါက Picsum မှ ပုံအသစ် ဒေါင်းလုဒ်ဆွဲမည်
	log.Println("Fetching a new image from Lorem Picsum...")
	imageURL := getImageURL()
	resp, err := http.Get(imageURL)
	if err != nil {
		return fmt.Errorf("failed to fetch image: %w", err)
	}
	defer resp.Body.Close()

	// ၃။ ပုံကို PV Mount ထားသည့် File Path ထဲသို့ သွားသိမ်းမည်
	out, err := os.Create(imagePath)
	if err != nil {
		return fmt.Errorf("failed to create image file: %w", err)
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	return err
}

func imageHandler(w http.ResponseWriter, r *http.Request) {
	err := fetchAndCacheImage()
	if err != nil {
		http.Error(w, "Could not load image", http.StatusInternalServerError)
		return
	}
	// Image File ကို Client ဆီ ပြန်ပို့ပေးခြင်း
	http.ServeFile(w, r, imagePath)
}

const indexTemplate = `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Todo App</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 40px; max-width: 600px; }
        img { width: 100%; height: auto; border-radius: 8px; margin-bottom: 20px; }
        input[type="text"] { width: 70%; padding: 8px; font-size: 14px; }
        button { padding: 8px 12px; font-size: 14px; cursor: pointer; }
        ul { margin-top: 12px; line-height: 1.6; list-style: none; padding-left: 0; }
		li.todo { display: flex; align-items: center; justify-content: space-between;
                  gap: 12px; padding: 6px 0; border-bottom: 1px solid #eee; }
        .todo-text.done { text-decoration: line-through; color: #888; }
        .done-label { color: #2e7d32; font-weight: bold; font-size: 13px; white-space: nowrap; }
        form.inline { margin: 0; }
        form.inline button { padding: 4px 10px; font-size: 13px; white-space: nowrap; }
    </style>
</head>
<body>
    <h1>Todo App</h1>
    <img src="/image.jpg" alt="Hourly Random Image" style="max-width: 600px; height: auto;" />
    
    <form action="/" method="POST">
        <input type="text" name="todo" maxlength="140" placeholder="Enter a new todo (max 140 characters)..." required />
        <button type="submit">Send</button>
    </form>

	<h2>Todos</h2>
    <ul>
        {{range .}}
            <li class="todo">
                <span class="todo-text{{if .Done}} done{{end}}">{{.Text}}</span>

                {{if .Done}}
                    // <!-- ပြီးသွားသော Todo အတွက် ခလုတ်မပြတော့ဘဲ "Done" စာသားသာပြမည် -->
                    <span class="done-label">Done</span>
                {{else}}
                    // <!-- မပြီးသေးသော Todo အတွက် "Mark done" ခလုတ်ပြမည် -->
                    <form class="inline" action="/todos/done" method="POST">
                        <input type="hidden" name="id" value="{{.ID}}" />
                        <button type="submit">Mark done</button>
                    </form>
                {{end}}
            </li>
        {{else}}
            <li>No todos available</li>
        {{end}}
    </ul>

	<form action="/break" method="POST" style="margin-top: 12px;">
    	<button type="submit">Break the app</button>
	</form>
</body>
</html>
`;

func markDoneHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// ၁။ Form မှ todo id ကို ယူမည်
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Failed to parse form", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil || id <= 0 {
		http.Error(w, "Invalid todo id", http.StatusBadRequest)
		return
	}

	jsonData, err := json.Marshal(map[string]bool{"done": true})
	if err != nil {
		http.Error(w, "Failed to encode request", http.StatusInternalServerError)
		return
	}

	// ၂။ HTML form က PUT မပို့နိုင်သောကြောင့် frontend မှ backend ဆီ PUT /todos/<id> အဖြစ် ပြောင်းပို့မည်
	req, err := http.NewRequest(
		http.MethodPut,
		fmt.Sprintf("%s/todos/%d", getBackendURL(), id),
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		http.Error(w, "Failed to create request", http.StatusInternalServerError)
		return
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("Error marking todo %d as done: %v", id, err)
		http.Error(w, "Backend is unavailable", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		http.Error(
			w,
			fmt.Sprintf("Backend returned status: %s", resp.Status),
			http.StatusBadGateway,
		)
		return
	}

	// ၃။ စာရင်းအသစ်ပြန်ပြနိုင်ရန် GET "/" သို့ Redirect ပြန်လုပ်မည်
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func breakHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Frontend server က backend server ဆီ request ပို့မည်
	resp, err := http.Post(
		getBackendURL()+"/break",
		"application/json",
		nil,
	)
	if err != nil {
		log.Printf("Error breaking backend: %v", err)
		http.Error(w, "Could not break backend", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		http.Error(
			w,
			fmt.Sprintf("Backend returned status: %s", resp.Status),
			http.StatusBadGateway,
		)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	fmt.Fprintln(w, `
	<!DOCTYPE html>
	<html>
	<head>
		<meta charset="UTF-8">
		<title>App Broken</title>
	</head>
	<body>
		<h1>Break request sent</h1>
		<p>The backend is now unhealthy.</p>
		<p>Kubernetes should restart the backend pod soon.</p>
	</body>
	</html>`)
}

func frontendHealthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"status": "method not allowed",
		})
		return
	}

	client := &http.Client{
		Timeout: 2 * time.Second,
	}

	resp, err := client.Get(getBackendURL() + "/healthz")
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"status": "unhealthy",
		})
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"status": "unhealthy",
		})
		return
	}

	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
	})
}
// Main HTML Page Handler (`/`)
func indexHandler(w http.ResponseWriter, r *http.Request) {
	backendURL := getBackendURL()

	// ၁။ Form Submit (POST Method) ပြုလုပ်လိုက်ပါက Backend ဆီ Todo အသစ် လှမ်းပို့မည်
	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Failed to parse form", http.StatusBadRequest)
			return
		}

		todoText := r.FormValue("todo")
		if todoText != "" {
			newTodo := Todo{Text: todoText}
			jsonData, _ := json.Marshal(newTodo)

			// http://todo-backend-svc:5000/todos ဆီ POST Request ပို့ခြင်း
			resp, err := http.Post(backendURL+"/todos", "application/json", bytes.NewBuffer(jsonData))
			if err != nil {
				log.Printf("Error posting todo to backend: %v", err)
			} else {
				resp.Body.Close()
			}
		}

		// Form Resubmission မဖြစ်စေရန် GET "/" သို့ Redirect ပြန်လုပ်ခြင်း
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	// ၂။ GET Request ဖြစ်ပါက Backend မှ Todos စာရင်းကို Fetch လုပ်ယူမည်
	resp, err := http.Get(backendURL + "/todos")
	var todos []Todo

	if err == nil {
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			http.Error(
				w,
				"Backend is unhealthy",
				http.StatusBadGateway,
			)
			return
		}

		if err := json.NewDecoder(resp.Body).Decode(&todos); err != nil {
			http.Error(
				w,
				"Failed to decode backend response",
				http.StatusBadGateway,
			)
			return
		}
	} else {
		log.Printf("Error fetching todos from backend: %v", err)

		http.Error(
			w,
			"Backend is unavailable",
			http.StatusBadGateway,
		)
		return
	}

	// ၃။ Template ထဲ Todos ထည့်သွင်း၍ HTML Render လုပ်ခြင်း
	tmpl, err := template.New("index").Parse(indexTemplate)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	tmpl.Execute(w, todos)
}



func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	// http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
	// 	fmt.Fprintf(w, "Todo App v1.5")
	// })
	http.HandleFunc("/healthz", frontendHealthHandler)
	http.HandleFunc("/image.jpg", imageHandler)
	http.HandleFunc("/break", breakHandler)
	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/todos/done", markDoneHandler)

	// Exercise 1.2 လိုအပ်ချက်: "Server started in port NNNN"
	log.Printf("Server started in port %s\n", port)

	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}