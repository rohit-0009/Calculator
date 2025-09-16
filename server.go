package main

import (
	"encoding/json"
	"html/template"
	"log"
	"math"
	"net/http"
)

type Request struct {
	MonthlyInvestment float64 `json:"monthlyInvestment,omitempty"`
	Principal         float64 `json:"principal,omitempty"`
	AnnualRate        float64 `json:"annualRate"`
	Years             int     `json:"years"`
}

type Response struct {
	FutureValue   float64 `json:"futureValue"`
	TotalInvested float64 `json:"totalInvested,omitempty"`
	Gains         float64 `json:"gains"`
	Error         string  `json:"error,omitempty"`
}

func calculateSIP(monthly, rate float64, years int) (float64, float64, float64) {
	monthlyRate := rate / 100 / 12
	totalMonths := float64(years * 12)
	totalInvested := monthly * totalMonths
	if monthlyRate == 0 {
		return totalInvested, totalInvested, 0
	}
	futureValue := monthly * ((math.Pow(1+monthlyRate, totalMonths) - 1) / monthlyRate) * (1 + monthlyRate)
	return futureValue, totalInvested, futureValue - totalInvested
}

func calculateLumpsum(principal, rate float64, years int) (float64, float64) {
	futureValue := principal * math.Pow(1+rate/100, float64(years))
	return futureValue, futureValue - principal
}

func validate(amount, rate float64, years int) string {
	if amount <= 0 {
		return "Amount must be positive"
	}
	if rate < 0 {
		return "Rate cannot be negative"
	}
	if years <= 0 {
		return "Years must be positive"
	}
	return ""
}

func handleCalculation(w http.ResponseWriter, r *http.Request, isSIP bool) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", 405)
		return
	}
	var req Request
	if json.NewDecoder(r.Body).Decode(&req) != nil {
		http.Error(w, "Invalid JSON", 400)
		return
	}
	var resp Response
	if isSIP {
		if err := validate(req.MonthlyInvestment, req.AnnualRate, req.Years); err != "" {
			resp.Error = err
		} else {
			resp.FutureValue, resp.TotalInvested, resp.Gains = calculateSIP(req.MonthlyInvestment, req.AnnualRate, req.Years)
		}
	} else {
		if err := validate(req.Principal, req.AnnualRate, req.Years); err != "" {
			resp.Error = err
		} else {
			resp.FutureValue, resp.Gains = calculateLumpsum(req.Principal, req.AnnualRate, req.Years)
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		template.Must(template.New("").Parse(`<!DOCTYPE html><html><head><meta charset="UTF-8"><meta name="viewport" content="width=device-width, initial-scale=1.0"><title>Investment Calculator</title><style>*{margin:0;padding:0;box-sizing:border-box}body{font-family:'Segoe UI',Tahoma,Geneva,Verdana,sans-serif;background:linear-gradient(135deg,#667eea 0%,#764ba2 100%);min-height:100vh;padding:20px}.container{max-width:800px;margin:0 auto}.header{text-align:center;color:white;margin-bottom:40px}.header h1{font-size:2.5rem;margin-bottom:10px;text-shadow:2px 2px 4px rgba(0,0,0,0.3)}.header p{font-size:1.1rem;opacity:0.9}.tabs{display:flex;background:rgba(255,255,255,0.1);border-radius:15px 15px 0 0;overflow:hidden;backdrop-filter:blur(10px)}.tab{flex:1;padding:20px;text-align:center;background:transparent;border:none;color:white;font-size:1.1rem;font-weight:600;cursor:pointer;transition:all 0.3s ease}.tab.active{background:rgba(255,255,255,0.2);transform:translateY(-2px)}.tab:hover{background:rgba(255,255,255,0.15)}.calculator-container{background:white;border-radius:0 0 20px 20px;box-shadow:0 20px 40px rgba(0,0,0,0.1);overflow:hidden}.calculator{display:none;padding:40px}.calculator.active{display:block}.calculator h2{color:#333;margin-bottom:10px;font-size:1.8rem;text-align:center}.form-group{margin-bottom:25px}.form-group label{display:block;margin-bottom:8px;color:#555;font-weight:600;font-size:0.95rem}.form-group input{width:100%;padding:15px;border:2px solid #e1e5e9;border-radius:10px;font-size:1rem;transition:all 0.3s ease;background:#f8f9fa}.form-group input:focus{outline:none;border-color:#667eea;background:white;box-shadow:0 0 0 3px rgba(102,126,234,0.1)}.calculate-btn{width:100%;padding:18px;background:linear-gradient(135deg,#667eea 0%,#764ba2 100%);color:white;border:none;border-radius:12px;font-size:1.1rem;font-weight:600;cursor:pointer;transition:all 0.3s ease;margin-top:10px}.calculate-btn:hover{transform:translateY(-2px);box-shadow:0 10px 25px rgba(102,126,234,0.3)}.calculate-btn:active{transform:translateY(0)}.results{display:none;margin-top:30px;padding:25px;background:linear-gradient(135deg,#f8f9fa 0%,#e9ecef 100%);border-radius:15px;border-left:5px solid #667eea}.result-item{display:flex;justify-content:space-between;align-items:center;padding:15px 0;border-bottom:1px solid #dee2e6;font-size:1.05rem}.result-item:last-child{border-bottom:none;font-weight:700;font-size:1.2rem;color:#28a745}.result-item span:first-child{color:#495057;font-weight:600}.amount{font-weight:700;color:#667eea;font-size:1.1rem}.result-item:last-child .amount{color:#28a745;font-size:1.3rem}@media (max-width:768px){.container{padding:10px}.header h1{font-size:2rem}.calculator{padding:25px}.tab{padding:15px 10px;font-size:1rem}}</style></head><body><div class="container"><div class="header"><h1>💰 Investment Calculator</h1><p>Plan your financial future with SIP and Lumpsum calculations</p></div><div class="tabs"><button class="tab active" onclick="showCalculator('sip')">📈 SIP Calculator</button><button class="tab" onclick="showCalculator('lumpsum')">💎 Lumpsum Calculator</button></div><div class="calculator-container"><div id="sipCalculator" class="calculator active"><h2>SIP Calculator</h2><p style="text-align:center;color:#6c757d;margin-bottom:30px">Calculate returns on your monthly investments</p><form id="sipForm"><div class="form-group"><label for="sipAmount">Monthly Investment Amount (₹)</label><input type="number" id="sipAmount" placeholder="Enter amount (e.g., 5000)" required></div><div class="form-group"><label for="sipRate">Expected Annual Return (%)</label><input type="number" id="sipRate" step="0.1" placeholder="Enter rate (e.g., 12)" required></div><div class="form-group"><label for="sipYears">Investment Period (Years)</label><input type="number" id="sipYears" placeholder="Enter years (e.g., 10)" required></div><button type="submit" class="calculate-btn">Calculate SIP Returns</button></form><div id="sipResults" class="results"><div class="result-item"><span>💰 Total Amount Invested:</span><span id="sipInvested" class="amount"></span></div><div class="result-item"><span>📈 Total Gains:</span><span id="sipGains" class="amount"></span></div><div class="result-item"><span>🎯 Final Maturity Value:</span><span id="sipMaturity" class="amount"></span></div></div></div><div id="lumpsumCalculator" class="calculator"><h2>Lumpsum Calculator</h2><p style="text-align:center;color:#6c757d;margin-bottom:30px">Calculate returns on your one-time investment</p><form id="lumpsumForm"><div class="form-group"><label for="lumpsumAmount">One-time Investment Amount (₹)</label><input type="number" id="lumpsumAmount" placeholder="Enter amount (e.g., 100000)" required></div><div class="form-group"><label for="lumpsumRate">Expected Annual Return (%)</label><input type="number" id="lumpsumRate" step="0.1" placeholder="Enter rate (e.g., 12)" required></div><div class="form-group"><label for="lumpsumYears">Investment Period (Years)</label><input type="number" id="lumpsumYears" placeholder="Enter years (e.g., 10)" required></div><button type="submit" class="calculate-btn">Calculate Lumpsum Returns</button></form><div id="lumpsumResults" class="results"><div class="result-item"><span>💰 Initial Investment:</span><span id="lumpsumInvested" class="amount"></span></div><div class="result-item"><span>📈 Total Gains:</span><span id="lumpsumGains" class="amount"></span></div><div class="result-item"><span>🎯 Final Maturity Value:</span><span id="lumpsumMaturity" class="amount"></span></div></div></div></div></div><script>function formatCurrency(a){return'₹'+a.toLocaleString('en-IN',{maximumFractionDigits:0})}function showCalculator(t){document.getElementById('sipCalculator').classList.remove('active');document.getElementById('lumpsumCalculator').classList.remove('active');document.querySelectorAll('.tab').forEach(tab=>tab.classList.remove('active'));if(t==='sip'){document.getElementById('sipCalculator').classList.add('active');document.querySelector('.tab:first-child').classList.add('active')}else{document.getElementById('lumpsumCalculator').classList.add('active');document.querySelector('.tab:last-child').classList.add('active')}}async function handleSubmit(e,url,inputs,results){e.preventDefault();const data={};inputs.forEach(i=>data[i.key]=i.type==='int'?parseInt(document.getElementById(i.id).value):parseFloat(document.getElementById(i.id).value));try{const response=await fetch(url,{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(data)});const result=await response.json();if(result.error){alert('Error: '+result.error)}else{results.forEach(r=>document.getElementById(r.id).textContent=formatCurrency(result[r.key]||data[r.key]));document.getElementById(results[0].container).style.display='block'}}catch{alert('Calculation error')}}document.getElementById('sipForm').addEventListener('submit',e=>handleSubmit(e,'/sip',[{key:'monthlyInvestment',id:'sipAmount',type:'float'},{key:'annualRate',id:'sipRate',type:'float'},{key:'years',id:'sipYears',type:'int'}],[{id:'sipInvested',key:'totalInvested',container:'sipResults'},{id:'sipGains',key:'gains'},{id:'sipMaturity',key:'futureValue'}]));document.getElementById('lumpsumForm').addEventListener('submit',e=>handleSubmit(e,'/lumpsum',[{key:'principal',id:'lumpsumAmount',type:'float'},{key:'annualRate',id:'lumpsumRate',type:'float'},{key:'years',id:'lumpsumYears',type:'int'}],[{id:'lumpsumInvested',key:'principal',container:'lumpsumResults'},{id:'lumpsumGains',key:'gains'},{id:'lumpsumMaturity',key:'futureValue'}]));</script></body></html>`)).Execute(w, nil)
	})
	http.HandleFunc("/sip", func(w http.ResponseWriter, r *http.Request) { handleCalculation(w, r, true) })
	http.HandleFunc("/lumpsum", func(w http.ResponseWriter, r *http.Request) { handleCalculation(w, r, false) })
	log.Println("Server starting on :3000")
	log.Fatal(http.ListenAndServe(":3000", nil))
}