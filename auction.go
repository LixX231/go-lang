package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"sync"
	"time"
)

type Bid struct {
	Bidder    string    `json:"bidder"`
	Amount    float64   `json:"amount"`
	CreatedAt time.Time `json:"created_at"`
}

type Lot struct {
	ID           int       `json:"id"`
	Title        string    `json:"title"`
	CurrentPrice float64   `json:"current_price"`
	Winner       string    `json:"winner"`
	EndsAt       time.Time `json:"ends_at"`
	IsClosed     bool      `json:"is_closed"`
	Bids         []Bid     `json:"bids"`
}

type Auction struct {
	mu     sync.RWMutex
	lots   map[int]*Lot
	nextID int
}

func NewAuction() *Auction {
	return &Auction{
		lots:   make(map[int]*Lot),
		nextID: 1,
	}
}

func (a *Auction) CreateLot(title string, startPrice float64, duration time.Duration) *Lot {
	a.mu.Lock()
	defer a.mu.Unlock()
	lot := &Lot{
		ID:           a.nextID,
		Title:        title,
		CurrentPrice: startPrice,
		EndsAt:       time.Now().Add(duration),
		Bids:         make([]Bid, 0),
	}
	a.lots[lot.ID] = lot
	a.nextID++

	time.AfterFunc(duration, func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		lot.IsClosed = true
	})
	return lot
}

func (a *Auction) PlaceBid(lotID int, bidder string, amount float64) (*Lot, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	lot, exists := a.lots[lotID]
	if !exists {
		return nil, fmt.Errorf("лот не найден")
	}
	if lot.IsClosed || time.Now().After(lot.EndsAt) {
		lot.IsClosed = true
		return nil, fmt.Errorf("торги завершены")
	}
	if amount <= lot.CurrentPrice {
		return nil, fmt.Errorf("ставка должна быть больше %.2f", lot.CurrentPrice)
	}

	lot.CurrentPrice = amount
	lot.Winner = bidder
	lot.Bids = append(lot.Bids, Bid{
		Bidder:    bidder,
		Amount:    amount,
		CreatedAt: time.Now(),
	})
	return lot, nil
}

const htmlPage = `<!DOCTYPE html>
<html lang="ru">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Аукцион</title>
  <style>
    :root {
      --bg: #f4f5f7;
      --surface: #ffffff;
      --surface-subtle: #fafafa;
      --border: #e2e5e9;
      --text: #1f2328;
      --text-muted: #656d76;
      --btn-bg: #24292f;
      --btn-hover: #32383f;
      --btn-text: #ffffff;
      --radius: 8px;
    }

    * { box-sizing: border-box; }

    body {
      margin: 0;
      padding: 32px 16px;
      font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Inter, sans-serif;
      font-size: 14px;
      line-height: 1.5;
      color: var(--text);
      background-color: var(--bg);
    }

    .container {
      max-width: 840px;
      margin: 0 auto;
    }

    .header {
      display: flex;
      justify-content: space-between;
      align-items: center;
      flex-wrap: wrap;
      gap: 16px;
      margin-bottom: 24px;
    }

    h1 { margin: 0; font-size: 24px; font-weight: 600; letter-spacing: -0.02em; }
    h2 { margin: 28px 0 14px; font-size: 17px; font-weight: 600; color: var(--text); }
    h3 { margin: 0 0 12px; font-size: 15px; font-weight: 600; }

    .panel {
      background: var(--surface);
      border: 1px solid var(--border);
      border-radius: var(--radius);
      padding: 18px 20px;
    }

    .bidder-box {
      display: flex;
      align-items: center;
      gap: 10px;
      background: var(--surface);
      border: 1px solid var(--border);
      border-radius: var(--radius);
      padding: 8px 12px;
    }

    .bidder-box label {
      font-size: 13px;
      color: var(--text-muted);
      white-space: nowrap;
    }

    .form-row {
      display: flex;
      flex-wrap: wrap;
      gap: 10px;
    }

    input {
      height: 36px;
      padding: 0 12px;
      font-size: 14px;
      color: var(--text);
      background: var(--surface);
      border: 1px solid var(--border);
      border-radius: 6px;
      outline: none;
      transition: border-color 0.15s ease, background-color 0.15s ease;
    }

    input:focus { border-color: #8c959f; }
    input#title { flex: 2 1 200px; }
    input#price, input#duration { flex: 1 1 120px; }

    input#bidderName {
      height: 32px;
      width: 170px;
      background: var(--surface-subtle);
    }

    button {
      height: 36px;
      padding: 0 16px;
      font-size: 14px;
      font-weight: 500;
      color: var(--btn-text);
      background: var(--btn-bg);
      border: none;
      border-radius: 6px;
      cursor: pointer;
      white-space: nowrap;
      transition: background-color 0.15s ease;
    }

    button:hover { background: var(--btn-hover); }

    .lots-grid {
      display: grid;
      grid-template-columns: repeat(auto-fill, minmax(360px, 1fr));
      gap: 16px;
    }

    .lot-card {
      background: var(--surface);
      border: 1px solid var(--border);
      border-radius: var(--radius);
      padding: 18px 20px;
      display: flex;
      flex-direction: column;
      gap: 12px;
    }

    .lot-card.is-closed {
      background: var(--surface-subtle);
      border-color: #d8dee4;
    }

    .lot-top {
      display: flex;
      justify-content: space-between;
      align-items: flex-start;
      gap: 12px;
    }

    .lot-title { margin: 0; font-size: 16px; font-weight: 600; word-break: break-word; }

    .status-badge {
      font-size: 12px;
      font-weight: 500;
      padding: 3px 8px;
      border-radius: 999px;
      background: #eef1f4;
      color: var(--text);
      white-space: nowrap;
    }

    .lot-card.is-closed .status-badge {
      background: #e5e8ec;
      color: var(--text-muted);
    }

    .lot-meta {
      display: flex;
      justify-content: space-between;
      gap: 12px;
      padding: 10px 12px;
      background: var(--surface-subtle);
      border: 1px solid var(--border);
      border-radius: 6px;
      font-size: 13px;
    }

    .lot-meta span { color: var(--text-muted); display: block; font-size: 12px; }
    .lot-meta strong { font-size: 15px; font-weight: 600; }

    .bid-controls { display: flex; gap: 8px; }
    .bid-controls input { flex: 1; min-width: 0; }

    .bids-section { border-top: 1px solid var(--border); padding-top: 10px; }

    .bids-title {
      font-size: 12px;
      font-weight: 600;
      color: var(--text-muted);
      text-transform: uppercase;
      letter-spacing: 0.04em;
      margin-bottom: 6px;
    }

    .bids-list {
      list-style: none;
      margin: 0;
      padding: 0;
      max-height: 130px;
      overflow-y: auto;
      font-size: 13px;
    }

    .bids-list li {
      display: flex;
      justify-content: space-between;
      gap: 8px;
      padding: 4px 0;
      border-bottom: 1px solid #f0f2f5;
    }

    .bids-list li:last-child { border-bottom: none; }

    .bid-time { color: var(--text-muted); font-size: 12px; white-space: nowrap; }

    .empty-state {
      color: var(--text-muted);
      background: var(--surface);
      border: 1px dashed var(--border);
      border-radius: var(--radius);
      padding: 24px;
      text-align: center;
    }

    @media (max-width: 460px) {
      .lots-grid { grid-template-columns: 1fr; }
    }
  </style>
</head>
<body>
  <div class="container">
    <div class="header">
      <h1>Аукцион</h1>
      <div class="bidder-box">
        <label for="bidderName">Участник</label>
        <input type="text" id="bidderName" value="Участник 1">
      </div>
    </div>

    <div class="panel">
      <h3>Создать лот</h3>
      <div class="form-row">
        <input type="text" id="title" placeholder="Название лота">
        <input type="number" id="price" placeholder="Начальная цена" min="1">
        <input type="number" id="duration" placeholder="Секунды" value="60" min="5">
        <button onclick="createLot()">Создать</button>
      </div>
    </div>

    <h2>Лоты</h2>
    <div id="lotsList" class="lots-grid">
      <p class="empty-state" id="emptyMsg">Загрузка...</p>
    </div>
  </div>

  <script>
    function formatTime(isoString) {
      const d = new Date(isoString);
      return d.toLocaleTimeString('ru-RU');
    }

    async function fetchLots() {
      const res = await fetch('/lots');
      const lots = await res.json();
      const container = document.getElementById('lotsList');

      if (!Array.isArray(lots) || lots.length === 0) {
        container.classList.remove('lots-grid');
        container.innerHTML = '<p class="empty-state" id="emptyMsg">Лотов пока нет.</p>';
        return;
      }

      container.classList.add('lots-grid');
      const emptyMsg = document.getElementById('emptyMsg');
      if (emptyMsg) emptyMsg.remove();

      lots.forEach(lot => {
        const secondsLeft = Math.max(0, Math.floor((new Date(lot.ends_at) - new Date()) / 1000));
        const isClosed = lot.is_closed || secondsLeft === 0;
        const minNextBid = lot.current_price + 10;

        let card = document.getElementById('card-' + lot.id);
        if (!card) {
          card = document.createElement('div');
          card.id = 'card-' + lot.id;
          card.className = 'lot-card';
          card.innerHTML = ` + "`" + `
            <div class="lot-top">
              <h3 class="lot-title">#${lot.id} ${lot.title}</h3>
              <span class="status-badge" id="status-${lot.id}"></span>
            </div>
            <div class="lot-meta">
              <div>
                <span>Текущая цена</span>
                <strong id="price-${lot.id}"></strong>
              </div>
              <div>
                <span>Лидер</span>
                <strong id="winner-${lot.id}"></strong>
              </div>
            </div>
            <div class="bid-controls" id="controls-${lot.id}">
              <input type="number" id="bid-${lot.id}" value="${minNextBid}">
              <button onclick="placeBid(${lot.id})">Сделать ставку</button>
            </div>
            <div class="bids-section">
              <div class="bids-title">История ставок</div>
              <ul class="bids-list" id="bids-${lot.id}"></ul>
            </div>
          ` + "`" + `;
          container.appendChild(card);
        }

        card.classList.toggle('is-closed', isClosed);
        document.getElementById('price-' + lot.id).textContent = lot.current_price;
        document.getElementById('winner-' + lot.id).textContent = lot.winner || 'нет';

        const status = document.getElementById('status-' + lot.id);
        const controls = document.getElementById('controls-' + lot.id);
        const input = document.getElementById('bid-' + lot.id);

        if (isClosed) {
          status.textContent = 'Закрыт';
          if (controls) controls.style.display = 'none';
        } else {
          if (controls) controls.style.display = 'flex';
          status.textContent = secondsLeft + ' сек.';
          if (document.activeElement !== input && parseFloat(input.value) <= lot.current_price) {
            input.value = minNextBid;
          }
        }

        const bidsList = document.getElementById('bids-' + lot.id);
        const bids = Array.isArray(lot.bids) ? [...lot.bids].reverse() : [];
        if (bids.length === 0) {
          bidsList.innerHTML = '<li>Ставок пока нет</li>';
        } else {
          bidsList.innerHTML = bids.map(b =>
            '<li><span>' + b.amount + ' — ' + b.bidder + '</span><span class="bid-time">' + formatTime(b.created_at) + '</span></li>'
          ).join('');
        }
      });
    }

    async function createLot() {
      const title = document.getElementById('title').value;
      const start_price = parseFloat(document.getElementById('price').value);
      const duration_sec = parseInt(document.getElementById('duration').value);

      if (!title || !start_price) return alert('Заполните название и цену');

      await fetch('/lots', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ title, start_price, duration_sec })
      });

      document.getElementById('title').value = '';
      document.getElementById('price').value = '';
      fetchLots();
    }

    async function placeBid(lotId) {
      const bidder = document.getElementById('bidderName').value || 'Аноним';
      const input = document.getElementById('bid-' + lotId);
      const amount = parseFloat(input.value);

      const res = await fetch('/bid?id=' + lotId, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ bidder, amount })
      });

      if (!res.ok) {
        alert('Ошибка: ' + await res.text());
      } else {
        input.blur();
      }
      fetchLots();
    }

    setInterval(fetchLots, 1000);
    fetchLots();
  </script>
</body>
</html>`

func main() {
	auction := NewAuction()

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, htmlPage)
	})

	http.HandleFunc("/lots", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Method {
		case http.MethodGet:
			auction.mu.RLock()
			list := make([]*Lot, 0, len(auction.lots))
			for _, lot := range auction.lots {
				list = append(list, lot)
			}
			auction.mu.RUnlock()

			sort.Slice(list, func(i, j int) bool { return list[i].ID > list[j].ID })
			json.NewEncoder(w).Encode(list)

		case http.MethodPost:
			var req struct {
				Title       string  `json:"title"`
				StartPrice  float64 `json:"start_price"`
				DurationSec int     `json:"duration_sec"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			lot := auction.CreateLot(req.Title, req.StartPrice, time.Duration(req.DurationSec)*time.Second)
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(lot)
		}
	})

	http.HandleFunc("/bid", func(w http.ResponseWriter, r *http.Request) {
		lotID, err := strconv.Atoi(r.URL.Query().Get("id"))
		if err != nil {
			http.Error(w, "Некорректный ID", http.StatusBadRequest)
			return
		}

		var req struct {
			Bidder string  `json:"bidder"`
			Amount float64 `json:"amount"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		lot, err := auction.PlaceBid(lotID, req.Bidder, req.Amount)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(lot)
	})

	fmt.Println("Сервер запущен: http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
