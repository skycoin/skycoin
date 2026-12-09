// The approximate USD value of amounts, read in the browser from the source
// the coin names, as the Angular wallet's price.service.ts did: coinpaprika
// /v1/tickers/<id>?quotes=USD or coingecko /simple/price?ids=<id>. It shows
// nothing while it has no price younger than staleAfter.
(function () {
	'use strict';
	var refreshEvery = 10 * 60 * 1000;
	var retryEvery = 30 * 1000;
	var staleAfter = 20 * 60 * 1000;
	var body = document.body;
	var id = body && body.getAttribute('data-price-id');
	if (!id) return;
	var source = body.getAttribute('data-price-source') === 'coingecko' ? 'coingecko' : 'coinpaprika';
	var key = 'ui2-price:' + source + ':' + id;
	var timer = 0;
	var money;
	try {
		money = new Intl.NumberFormat(document.documentElement.lang || 'en', { style: 'currency', currency: 'USD', minimumFractionDigits: 2, maximumFractionDigits: 2 });
	} catch (_) {
		money = new Intl.NumberFormat('en', { style: 'currency', currency: 'USD' });
	}

	function cached() {
		try {
			var v = JSON.parse(localStorage.getItem(key) || 'null');
			if (v && typeof v.usd === 'number' && isFinite(v.usd) && v.usd > 0 && typeof v.at === 'number') return v;
		} catch (_) { /* private mode or a bad entry */ }
		return null;
	}
	function remember(usd) {
		try { localStorage.setItem(key, JSON.stringify({ usd: usd, at: Date.now() })); } catch (_) { /* private mode */ }
	}
	// current is the price, or 0 when none is fresh enough to show.
	function current() {
		var v = cached();
		return v && Date.now() - v.at < staleAfter ? v.usd : 0;
	}

	function url() {
		var q = encodeURIComponent(id);
		if (source === 'coingecko') return 'https://api.coingecko.com/api/v3/simple/price?ids=' + q + '&vs_currencies=usd';
		return 'https://api.coinpaprika.com/v1/tickers/' + q + '?quotes=USD';
	}
	function priceOf(r) {
		var v = source === 'coingecko' ? r && r[id] && r[id].usd : r && r.quotes && r.quotes.USD && r.quotes.USD.price;
		if (typeof v !== 'number' || !isFinite(v) || v <= 0) throw new Error('no price');
		return v;
	}
	function fetchPrice() {
		clearTimeout(timer);
		fetch(url(), { credentials: 'omit', referrerPolicy: 'no-referrer' })
			.then(function (r) { if (!r.ok) throw new Error(r.status); return r.json(); })
			.then(function (r) { remember(priceOf(r)); fill(); timer = setTimeout(fetchPrice, refreshEvery); })
			.catch(function () { fill(); timer = setTimeout(fetchPrice, retryEvery); });
	}

	function amountOf(s) {
		var n = parseFloat(String(s || '').replace(/[^0-9.\-]/g, ''));
		return isFinite(n) ? Math.abs(n) : NaN;
	}
	function say(msg, usd) {
		return (msg || '').replace('{usd}', money.format(usd)).replace('{source}', source);
	}
	function show(el, text) {
		el.textContent = text;
		el.title = text ? say(body.getAttribute('data-msg-usd-note'), 0) : '';
		el.hidden = !text;
	}
	function total(el, price) {
		var form = el.closest('form');
		if (!form || !price) return show(el, '');
		var sum = 0, any = false;
		form.querySelectorAll('input[name="coins"], input[name="amount"]').forEach(function (i) {
			if (i.type === 'hidden' || i.value.trim() === '') return;
			var n = amountOf(i.value);
			if (!isNaN(n)) { sum += n; any = true; }
		});
		show(el, any ? say(body.getAttribute('data-msg-usd-total'), sum * price) : '');
	}
	function fill() {
		var price = current();
		document.querySelectorAll('[data-usd]').forEach(function (el) {
			var n = amountOf(el.getAttribute('data-usd'));
			show(el, price && !isNaN(n) ? say(body.getAttribute('data-msg-usd'), n * price) : '');
		});
		document.querySelectorAll('[data-usd-total]').forEach(function (el) { total(el, price); });
	}

	document.addEventListener('input', function (e) {
		var t = e.target;
		if (!t || (t.name !== 'coins' && t.name !== 'amount')) return;
		var form = t.closest('form');
		if (form) form.querySelectorAll('[data-usd-total]').forEach(function (el) { total(el, current()); });
	});
	document.addEventListener('htmx:afterSettle', fill);
	var v = cached();
	fill();
	if (v && Date.now() - v.at < refreshEvery) timer = setTimeout(fetchPrice, refreshEvery - (Date.now() - v.at));
	else fetchPrice();
})();
