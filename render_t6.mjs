// render_t6.mjs — render tiap slide .html ke PNG 1920x1080 + PDF, lalu cek overflow.
// pakai: node render_t6.mjs <file.html> <outdir>
import { chromium } from 'playwright';
import fs from 'fs';
import path from 'path';

const html = process.argv[2] || 'T6-SunSmile-DataFlow.html';
const outdir = process.argv[3] || 'T6-export';
const abs = path.resolve(html);
fs.mkdirSync(outdir, { recursive: true });

const browser = await chromium.launch();
const page = await browser.newPage({ viewport: { width: 1920, height: 1080 }, deviceScaleFactor: 2 });
await page.goto('file://' + abs.replace(/\\/g, '/'), { waitUntil: 'networkidle' });
await page.waitForTimeout(1500);

const n = await page.evaluate(() => document.querySelectorAll('.slide').length);
console.log('SLIDES:', n);

const report = [];
for (let i = 0; i < n; i++) {
  await page.evaluate((idx) => {
    // tampilkan slide ke-idx saja, semua animasi ke state akhir
    document.querySelectorAll('.slide').forEach((s, j) => {
      s.classList.toggle('active', j === idx);
      s.classList.toggle('visible', j === idx);
    });
  }, i);
  await page.waitForTimeout(700);

  const extra = await page.evaluate(() => {
    const out = [];
    document.querySelectorAll('.slide.visible').forEach(s => {
      // cek elemen yang melewati batas slide (overflow)
      s.querySelectorAll('h1,h2,h3,h4,p,table,.card,.grid2,.grid3,.diagram-frame').forEach(el => {
        const r = el.getBoundingClientRect();
        if (r.height > 0 && el.scrollHeight > el.clientHeight + 4 && el.clientHeight > 0) {
          out.push('OVERFLOW-Y: ' + el.className + ' (' + el.scrollHeight + '>' + el.clientHeight + ')');
        }
      });
    });
    return out;
  });
  report.push({ slide: i + 1, issues: extra });

  await page.screenshot({ path: path.join(outdir, `slide-${String(i + 1).padStart(2, '0')}.png`) });
}

// PDF penuh (semua slide) dari mode print
await page.emulateMedia({ media: 'print' });
await page.pdf({ path: path.join(outdir, 'T6-SunSmile-DataFlow.pdf'), width: '1920px', height: '1080px', printBackground: true, pageRanges: '' });
await page.emulateMedia({ media: 'screen' });

await browser.close();

let bad = 0;
for (const r of report) {
  if (r.issues.length) { bad++; console.log('SLIDE', r.slide, r.issues); }
}
console.log(bad === 0 ? 'OK: no overflow detected' : `WARN: ${bad} slide(s) with overflow`);
