const cards = document.querySelector('#cards');
const input = document.querySelector('#symbols');
let currentSymbols = 'AAPL,MSFT,GOOGL,TSLA';

const money = new Intl.NumberFormat('zh-CN', { style: 'currency', currency: 'USD' });
const percent = new Intl.NumberFormat('zh-CN', { maximumFractionDigits: 2, signDisplay: 'always' });

async function loadQuotes(symbols = currentSymbols) {
  currentSymbols = symbols;
  cards.innerHTML = '<div class="loading">正在加载行情...</div>';
  try {
    const response = await fetch(`/api/quotes?symbols=${encodeURIComponent(symbols)}`);
    if (!response.ok) throw new Error(`HTTP ${response.status}`);
    const payload = await response.json();
    render(payload.data || []);
  } catch (error) {
    cards.innerHTML = `<div class="error">行情加载失败：${error.message}</div>`;
  }
}

function render(quotes) {
  if (!quotes.length) {
    cards.innerHTML = '<div class="loading">暂无行情数据</div>';
    return;
  }
  cards.innerHTML = quotes.map((quote) => {
    const trend = quote.change >= 0 ? 'up' : 'down';
    return `<article class="card">
      <header><div><div class="symbol">${escapeHtml(quote.symbol)}</div><div class="name">${escapeHtml(quote.name)}</div></div><span class="change ${trend}">${percent.format(quote.changePct)}%</span></header>
      <div class="price">${money.format(quote.price)}</div>
      <div class="change ${trend}">${quote.change >= 0 ? '+' : ''}${quote.change.toFixed(2)}</div>
      <div class="time">更新时间：${new Date(quote.time).toLocaleString('zh-CN')}</div>
    </article>`;
  }).join('');
}

function escapeHtml(value) {
  return String(value).replace(/[&<>'"]/g, (char) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', "'": '&#39;', '"': '&quot;' }[char]));
}

document.querySelector('#search-form').addEventListener('submit', (event) => {
  event.preventDefault();
  loadQuotes(input.value.trim() || currentSymbols);
});
document.querySelector('#refresh').addEventListener('click', () => loadQuotes(currentSymbols));

loadQuotes();
