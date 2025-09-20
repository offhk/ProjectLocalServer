package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"
)

var (
	isRunning  bool
	waitTimeMS int
	baseURL    string
	raceDate   string
	raceNo     string
	betData    string
	eatData    string
	mu         sync.RWMutex
)

func init() {
	isRunning = false
	baseURL = "https://infos.mdataone.com"
	raceDate = time.Now().Format("02-01-2006") //example: "10-09-2025"
	raceNo = "1"
	waitTimeMS = 1000
}

func fetchDataBET() (string, error) {
	url := fmt.Sprintf("%s/bdata?race_date=%s&race_type=3H&rc=%s&m=HK&c=2&lu=0", baseURL, raceDate, raceNo)

	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	log.Println(time.Now().Format("2006-01-02 15:04:05"), string(body))

	return string(body), nil
}

func fetchDataEAT() (string, error) {
	url := fmt.Sprintf("%s/edata?race_date=%s&race_type=3H&rc=%s&m=HK&c=2&lu=0", baseURL, raceDate, raceNo)

	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	log.Println(time.Now().Format("2006-01-02 15:04:05"), string(body))

	return string(body), nil
}

func updateData() {
	for {
		if !isRunning {
			time.Sleep(1 * time.Second)
			continue
		}

		bet, err := fetchDataBET()
		if err == nil {
			mu.Lock()
			betData = bet
			mu.Unlock()
		} else {
			log.Println("Error fetching BET:", err)
		}

		eat, err := fetchDataEAT()
		if err == nil {
			mu.Lock()
			eatData = eat
			mu.Unlock()
		} else {
			log.Println("Error fetching EAT:", err)
		}

		time.Sleep(time.Duration(waitTimeMS) * time.Millisecond)
	}
}

func handlerBet(w http.ResponseWriter, r *http.Request) {
	mu.RLock()
	defer mu.RUnlock()
	fmt.Fprint(w, betData)
}

func handlerEat(w http.ResponseWriter, r *http.Request) {
	mu.RLock()
	defer mu.RUnlock()
	fmt.Fprint(w, eatData)
}

func handlerHome(w http.ResponseWriter, r *http.Request) {
	html := `
	<!DOCTYPE html>
<html>
<head>
	<title>Live Data</title>
	<meta charset="UTF-8">
	<style>
		body { font-family: Arial, sans-serif; padding: 20px; }
		.box { padding: 10px; margin-bottom: 20px; border: 1px solid #ccc; border-radius: 8px; }
		table { width: 100%; border-collapse: collapse; }
		th, td { padding: 8px 12px; border: 1px solid #ccc; text-align: left; }
		th { background: #f5f5f5; }
		.true { color: green; font-weight: bold; }
		.false { color: red; font-weight: bold; }
	</style>
</head>
<body>
	<h1>📊 Live Race Data</h1>
	<div class="box">
		<h2>Configuration</h2>	
		<a href="/admin">
			<button>Edit</button>
		</a>
		<br>		
		<table id="configTable">
			<thead>
				<tr>
					<th>Key</th>
					<th>Value</th>
				</tr>
			</thead>
			<tbody>
<tr>
					<td>isRunning</td>
					<td id="isRunning" class="` + func() string {
		if isRunning {
			return "true"
		}
		return "false"
	}() + `">` + fmt.Sprintf("%t", isRunning) + `</td>
				</tr>
				<tr><td>waitTimeMS</td><td id="waitTimeMS">` + fmt.Sprintf("%d", waitTimeMS) + `</td></tr>
				<tr><td>baseURL</td><td id="baseURL">` + baseURL + `</td></tr>
				<tr><td>raceDate</td><td id="raceDate">` + raceDate + `</td></tr>
				<tr><td>raceNo</td><td id="raceNo">` + raceNo + `</td></tr>
			</tbody>
		</table>
	</div>

	<div class="box">
		<h2>BET Data</h2>
		<pre id="bet"></pre>
	</div>
	<div class="box">
		<h2>EAT Data</h2>
		<pre id="eat"></pre>
	</div>

	<script>
		async function refreshData() {
			console.log("Refreshing data...");
			try {
				// Fetch live race data
				let bet = await fetch('/bet').then(r => r.text());
				let eat = await fetch('/eat').then(r => r.text());
				document.getElementById('bet').textContent = bet;
				document.getElementById('eat').textContent = eat;
			} catch (e) {
				console.error("Error fetching data:", e);
			}
		}
		refreshData();
		setInterval(refreshData, 1000); // refresh every 1s
	</script>
</body>
</html>`
	fmt.Fprint(w, html)
}

func handlerAdmin(w http.ResponseWriter, r *http.Request) {
	html := `<!DOCTYPE html>
<html>
<head>
	<title>Admin Config</title>
	<meta charset="UTF-8">
	<style>
		body { font-family: Arial, sans-serif; padding: 20px; }
		form { max-width: 400px; }
		.box { padding: 15px; margin-bottom: 20px; border: 1px solid #ccc; border-radius: 8px; }
		.form-group { margin-bottom: 15px; }
		label { display: block; margin-bottom: 5px; font-weight: bold; }
		input[type="text"],
		input[type="number"] { 
			width: 100%; 
			padding: 8px; 
			border: 1px solid #ccc; 
			border-radius: 4px; 
		}
		.checkbox-group {
			display: flex;
			align-items: center;
			gap: 8px;
		}
		button { 
			padding: 10px 20px; 
			border: none; 
			border-radius: 4px; 
			background-color: #007BFF; 
			color: #fff; 
			cursor: pointer; 
		}
		button:hover { background-color: #0056b3; }
	</style>
</head>
<body>
	<h1>⚙️ Admin Configuration</h1>
	<div class="box">
		<form action="/admin/save" method="POST">
<div class="form-group checkbox-group">
				<input type="checkbox" id="isRunning" name="isRunning" ` + func() string {
		if isRunning {
			return "checked"
		}
		return ""
	}() + `>
				<label for="isRunning">Is Running</label>
			</div>

			<div class="form-group">
				<label for="waitTimeMS">Wait Time (ms)</label>
				<input type="number" id="waitTimeMS" name="waitTimeMS" value="` + fmt.Sprintf("%d", waitTimeMS) + `" required>
			</div>

			<div class="form-group">
				<label for="baseURL">Base URL</label>
				<input type="text" id="baseURL" name="baseURL" value="` + baseURL + `" required>
			</div>

			<div class="form-group">
				<label for="raceDate">Race Date</label>
				<input type="text" id="raceDate" name="raceDate" value="` + raceDate + `" required>
			</div>

			<div class="form-group">
				<label for="raceNo">Race No</label>
				<input type="text" id="raceNo" name="raceNo" value="` + raceNo + `" required>
			</div>

			<button type="submit">Save</button>
		</form>
	</div>
</body>
</html>`
	fmt.Fprint(w, html)
}

func handlerAdminSave(w http.ResponseWriter, r *http.Request) {
	// Ensure it's a POST
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse form
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Error parsing form", http.StatusBadRequest)
		return
	}

	// Retrieve form values
	waitTimeStr := r.FormValue("waitTimeMS")
	baseURL = r.FormValue("baseURL")
	raceDate = r.FormValue("raceDate")
	raceNo = r.FormValue("raceNo")

	_, err := time.Parse("02-01-2006", raceDate)
	if err != nil {
		http.Error(w, "Invalid raceDate", http.StatusBadRequest)
		return
	}

	// Convert waitTimeMS to int
	wt, err := strconv.Atoi(waitTimeStr)
	if err != nil {
		http.Error(w, "Invalid waitTimeMS", http.StatusBadRequest)
		return
	}
	waitTimeMS = wt

	// ✅ Capture checkbox as bool
	isRunning = r.FormValue("isRunning") != ""

	// Redirect back to admin page
	http.Redirect(w, r, "/", http.StatusSeeOther) // 303 preferred for POST->GET
}

func main() {
	go updateData() // start fetching in background

	http.HandleFunc("/", handlerHome)
	http.HandleFunc("/admin", handlerAdmin)
	http.HandleFunc("/admin/save", handlerAdminSave)
	http.HandleFunc("/bet", handlerBet)
	http.HandleFunc("/eat", handlerEat)

	log.Println("🌍 Server running at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
