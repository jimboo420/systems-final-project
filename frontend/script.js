const BASE = 'http://localhost:3000';

async function callAPI(path, resultId, btn) {
  const el = document.getElementById(resultId);
  btn.classList.add('loading');
  btn.textContent = 'Loading…';
  el.classList.remove('visible', 'error');
  try {
    const r = await fetch(BASE + path);
    const data = await r.json();
    el.textContent = JSON.stringify(data, null, 2);
    el.classList.add('visible');
    if (!r.ok) el.classList.add('error');
  } catch (e) {
    el.textContent = 'Could not reach API. Make sure the Go server is running on :3000';
    el.classList.add('visible', 'error');
  }
  btn.classList.remove('loading');
  btn.textContent = 'Fetch';
}

async function callYearAPI(btn) {
  const year = document.getElementById('yearInput').value || '2026';
  await callAPI(`/api/holidays/year/${year}`, 'res8', btn);
}

// ── Auto-load today check + next holiday ─────────────────────────────────────
async function loadHero() {
  try {
    const [todayRes, nextRes] = await Promise.all([
      fetch(BASE + '/api/holidays/today-check').then(r => r.json()),
      fetch(BASE + '/api/holidays/next').then(r => r.json()),
    ]);

    // Today
    const icon    = document.getElementById('todayIcon');
    const badge   = document.getElementById('todayBadge');
    const title   = document.getElementById('todayTitle');
    const msg     = document.getElementById('todayMsg');
    if (todayRes.isHoliday) {
      icon.textContent  = '🎉';
      badge.textContent = 'Public Holiday';
      badge.style.background = '#198754';
      badge.style.color = 'white';
      title.textContent = todayRes.occasion;
    } else {
      icon.textContent  = '💼';
      badge.textContent = 'Working Day';
      badge.style.background = '';
      badge.style.color = '';
      title.textContent = todayRes.date;
    }
    msg.textContent = todayRes.message;

    // Next
    const nextInfo = document.getElementById('nextInfo');
    const nextDays = document.getElementById('nextDays');
    if (nextRes.occasion) {
      nextInfo.textContent = `${nextRes.occasion} — ${nextRes.date}`;
      nextDays.textContent = `${nextRes.daysAway} day${nextRes.daysAway !== 1 ? 's' : ''} away`;
    } else {
      nextInfo.textContent = nextRes.message || 'No upcoming holidays.';
    }
  } catch (e) {
    document.getElementById('todayTitle').textContent = 'API not reachable';
    document.getElementById('todayMsg').textContent   = 'Start the Go server with: go run main.go';
  }
}

// ── Populate full holiday table ───────────────────────────────────────────────
async function loadTable() {
  try {
    const data = await fetch(BASE + '/api/holidays/year/2026').then(r => r.json());
    const tbody = document.getElementById('holidayTable');
    if (!data.holidays) return;
    tbody.innerHTML = data.holidays.map((h, i) => `
      <tr>
        <td style="color:var(--text-muted);font-size:0.8rem">${String(i+1).padStart(2,'0')}</td>
        <td>${h.day}</td>
        <td>${h.date}, ${h.year}</td>
        <td>${h.occasion}</td>
      </tr>`).join('');
  } catch (e) { /* silent */ }
}

loadHero();
loadTable();