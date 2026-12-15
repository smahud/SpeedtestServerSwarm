const WebSocket = require('ws');
const url = process.argv[2];
const w = new WebSocket(url, { rejectUnauthorized: false });
const replies = [];
let stage = 0, pings = 0;
const done = (label) => { console.log('VERDICT ' + label); replies.forEach(r => console.log('  ' + JSON.stringify(r))); try { w.close(); } catch (e) {} process.exit(0); };
const timer = setTimeout(() => done('TIMEOUT'), 9000);
w.on('open', () => { replies.push('OPEN'); w.send('HI 6f1f4a33-1111-2222-3333-444455556666'); });
w.on('error', (e) => { replies.push('ERR ' + e.message); });
w.on('close', (code) => { replies.push('CLOSE code=' + code); });
w.on('message', (data) => {
  const d = data.toString();
  replies.push('S->C ' + d.slice(0, 90));
  if (d.startsWith('HELLO') && stage === 0) { stage = 1; w.send('GETIP'); }
  else if (d.startsWith('YOURIP') && stage === 1) { stage = 2; w.send('CAPABILITIES'); }
  else if (d.startsWith('CAPABILITIES') && stage === 2) { stage = 3; w.send('PING '); }
  else if (d.startsWith('PONG')) { pings++; if (pings < 5) { w.send('PING ' + Date.now()); } else { clearTimeout(timer); setTimeout(() => done('SEQ_DONE'), 250); } }
});
