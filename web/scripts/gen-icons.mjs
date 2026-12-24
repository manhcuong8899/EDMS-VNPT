// Sinh biểu tượng PWA PNG nền xanh (#005BAB) có chữ "E" trắng, kích thước 192/512 + maskable.
// Dùng pdfkit? Không — tự dựng PNG tối giản bằng zlib (ảnh đặc màu + ô chữ vẽ bằng pixel).
// Mục đích: tạo tệp PNG HỢP LỆ cho manifest. Chạy: node scripts/gen-icons.mjs
import { deflateSync } from 'node:zlib';
import { writeFileSync, mkdirSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const RA = fileURLToPath(import.meta.url);
const PUBLIC = join(dirname(RA), '..', 'public');
mkdirSync(PUBLIC, { recursive: true });

const BG = [0x00, 0x5b, 0xab];
const FG = [0xff, 0xff, 0xff];

function crc32(buf) {
  let c = ~0;
  for (let i = 0; i < buf.length; i++) {
    c ^= buf[i];
    for (let k = 0; k < 8; k++) c = (c >>> 1) ^ (0xedb88320 & -(c & 1));
  }
  return (~c) >>> 0;
}

function chunk(type, data) {
  const len = Buffer.alloc(4);
  len.writeUInt32BE(data.length, 0);
  const t = Buffer.from(type, 'ascii');
  const crc = Buffer.alloc(4);
  crc.writeUInt32BE(crc32(Buffer.concat([t, data])), 0);
  return Buffer.concat([len, t, data, crc]);
}

// Vẽ chữ "E" bằng khối chữ nhật trong vùng trung tâm.
function veChu(x, y, size) {
  const m = size * 0.28; // lề
  const w = size - 2 * m;
  const t = w * 0.18; // độ dày nét
  const left = m;
  const top = m;
  const inX = x - left;
  const inY = y - top;
  if (inX < 0 || inY < 0 || inX >= w || inY >= w) return false;
  if (inX < t) return true; // thanh dọc
  if (inY < t) return true; // ngang trên
  if (inY >= w - t) return true; // ngang dưới
  if (inY >= w / 2 - t / 2 && inY < w / 2 + t / 2 && inX < w * 0.8) return true; // ngang giữa
  return false;
}

function png(size, { maskable }) {
  const safe = maskable ? Math.round(size * 0.1) : 0; // vùng an toàn maskable
  const ihdr = Buffer.alloc(13);
  ihdr.writeUInt32BE(size, 0);
  ihdr.writeUInt32BE(size, 4);
  ihdr[8] = 8; // bit depth
  ihdr[9] = 2; // color type RGB
  const rows = [];
  for (let y = 0; y < size; y++) {
    const row = Buffer.alloc(1 + size * 3);
    row[0] = 0; // filter none
    for (let x = 0; x < size; x++) {
      const chu = veChu(x - safe, y - safe, size - 2 * safe);
      const c = chu ? FG : BG;
      const o = 1 + x * 3;
      row[o] = c[0];
      row[o + 1] = c[1];
      row[o + 2] = c[2];
    }
    rows.push(row);
  }
  const idat = deflateSync(Buffer.concat(rows));
  const sig = Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]);
  return Buffer.concat([
    sig,
    chunk('IHDR', ihdr),
    chunk('IDAT', idat),
    chunk('IEND', Buffer.alloc(0)),
  ]);
}

const outs = [
  ['pwa-192x192.png', 192, { maskable: false }],
  ['pwa-512x512.png', 512, { maskable: false }],
  ['pwa-maskable-512x512.png', 512, { maskable: true }],
  ['apple-touch-icon.png', 180, { maskable: false }],
];
for (const [name, size, opt] of outs) {
  writeFileSync(join(PUBLIC, name), png(size, opt));
  console.log('đã sinh', name, size);
}
