#!/usr/bin/env node
// Ruleaza toata colectia Bruno (Bruno_tests/) din linia de comanda.
//
// Bruno CLI (bru 4.4.0) nu stie gRPC: orice cerere gRPC pica cu "Unsupported protocol grpc:".
// De aceea colectia se ruleaza in doi pasi:
//   1. cererile gRPC (A&A) se fac aici, cu @grpc/grpc-js si aceleasi optiuni proto ca Bruno, iar
//      scripturile lor (grpc:after-call-end) ruleaza in runtime-ul Bruno (@usebruno/js), deci
//      test(), expect() si bru.setVar() se comporta ca in aplicatie;
//   2. cererile HTTP se ruleaza cu `bru run`, pe o copie temporara a colectiei. In copie, un
//      script de folder preia variabilele setate la pasul 1 (de exemplu token-urile).
// Colectia din proiect nu se modifica. Copia temporara se sterge la final.
//
// Limitari: gRPC doar unary, doar scripturi grpc:after-call-end, fara metadata; cererile HTTP
// ruleaza dupa toate cele gRPC (in colectia actuala niciun test gRPC nu depinde de unul HTTP).
//
// Utilizare (din tools/bruno-runner):
//   npm install          o singura data
//   npm test             toata colectia ../../Bruno_tests
//   node run.js <cale>   alta colectie
// Stack-ul trebuie sa fie pornit (docker-compose up -d). Codul de iesire e 0 doar daca trece tot.
// Parolele din .env si token-urile nu apar in output.

const fs = require('fs');
const os = require('os');
const path = require('path');
const { spawn } = require('child_process');
const yaml = require('js-yaml');
const dotenv = require('dotenv');
const grpc = require('@grpc/grpc-js');
const protoLoader = require('@grpc/proto-loader');
const { GrpcScriptRuntime } = require('@usebruno/js');

const COL = path.resolve(process.argv[2] || path.join(__dirname, '..', '..', 'Bruno_tests'));
if (!fs.existsSync(path.join(COL, 'opencollection.yml'))) {
  console.error(`Nu gasesc o colectie Bruno (opencollection.yml) in ${COL}`);
  process.exit(2);
}
const collection = yaml.load(fs.readFileSync(path.join(COL, 'opencollection.yml'), 'utf8')) || {};
const ignored = new Set(['.git', 'node_modules', ...(collection.extensions?.bruno?.ignore || [])]);
const envFile = path.join(COL, '.env');
const dot = fs.existsSync(envFile) ? dotenv.parse(fs.readFileSync(envFile)) : {};
const processEnvVars = { ...process.env, ...dot }; // ca bru: env-ul procesului plus .env-ul colectiei
const runtimeVariables = {};

// --- Cenzurarea output-ului ---------------------------------------------------------------------
const SECRET_NAME = /pass|secret|token|key/i;
function secrets() {
  const fromEnv = Object.entries(dot).filter(([k]) => SECRET_NAME.test(k)).map(([, v]) => v);
  const fromVars = Object.entries(runtimeVariables).filter(([k]) => SECRET_NAME.test(k)).map(([, v]) => String(v));
  return [...fromEnv, ...fromVars].filter((v) => v.length >= 4);
}
function redact(text) {
  let out = String(text);
  for (const value of secrets()) out = out.split(value).join('[ascuns]');
  return out.replace(/eyJ[\w-]+\.[\w-]+\.[\w-]*/g, '[JWT]');
}

// --- Colectia, in ordinea din Bruno (seq) ---------------------------------------------------------
function entries(dir) {
  const out = [];
  for (const e of fs.readdirSync(dir, { withFileTypes: true })) {
    if (ignored.has(e.name) || e.name.startsWith('.')) continue;
    const full = path.join(dir, e.name);
    if (e.isDirectory()) {
      const folderFile = path.join(full, 'folder.yml');
      if (!fs.existsSync(folderFile)) continue;
      const folder = yaml.load(fs.readFileSync(folderFile, 'utf8')) || {};
      out.push({ kind: 'folder', name: e.name, full, seq: folder.info?.seq ?? Infinity });
    } else if (e.name.endsWith('.yml') && e.name !== 'folder.yml' && e.name !== 'opencollection.yml') {
      const doc = yaml.load(fs.readFileSync(full, 'utf8')) || {};
      out.push({ kind: 'request', name: e.name, full, doc, type: doc.info?.type, seq: doc.info?.seq ?? Infinity });
    }
  }
  return out.sort((a, b) => a.seq - b.seq || a.name.localeCompare(b.name));
}
const requestsIn = (dir) => entries(dir).flatMap((e) => (e.kind === 'folder' ? requestsIn(e.full) : [e]));

// Caile date lui bru: un folder intreg daca n-are nimic gRPC, altfel coboram in el.
function httpPaths(dir) {
  const all = requestsIn(dir);
  if (!all.some((r) => r.type === 'http')) return [];
  if (dir !== COL && all.every((r) => r.type === 'http')) return [path.relative(COL, dir)];
  return entries(dir).flatMap((e) => {
    if (e.kind === 'folder') return httpPaths(e.full);
    return e.type === 'http' ? [path.relative(COL, e.full)] : [];
  });
}

// --- Pasul 1: gRPC --------------------------------------------------------------------------------
// Optiunile cu care Bruno incarca fisierele .proto (@usebruno/requests, grpc-client.js).
const PROTO_OPTIONS = { keepCase: true, longs: String, enums: String, bytes: String, defaults: true, arrays: false, objects: false, oneofs: true };
const clients = new Map();

function interpolate(text) {
  return text.replace(/\{\{([^}]+)\}\}/g, (match, name) => {
    name = name.trim();
    if (name.startsWith('process.env.')) return processEnvVars[name.slice('process.env.'.length)] ?? match;
    return runtimeVariables[name] !== undefined ? String(runtimeVariables[name]) : match;
  });
}

function grpcCall(g) {
  const protoPath = path.resolve(COL, g.protoFilePath);
  const [, serviceName, methodName] = g.method.match(/^\/(.+)\/([^/]+)$/);
  const host = g.url.replace(/^grpcs?:\/\//, '');
  const key = `${protoPath}|${serviceName}|${host}`;
  if (!clients.has(key)) {
    const pkg = grpc.loadPackageDefinition(protoLoader.loadSync(protoPath, PROTO_OPTIONS));
    const Service = serviceName.split('.').reduce((o, k) => o?.[k], pkg);
    if (!Service) throw new Error(`serviciul ${serviceName} nu e in ${g.protoFilePath}`);
    const credentials = g.url.startsWith('grpcs://') ? grpc.credentials.createSsl() : grpc.credentials.createInsecure();
    clients.set(key, new Service(host, credentials));
  }
  const message = JSON.parse(interpolate(g.message?.[0]?.message ?? '{}'));
  return new Promise((resolve) => {
    clients.get(key)[methodName](message, { deadline: Date.now() + 10000 }, (err, res) => {
      if (err) resolve({ sent: message, response: { statusCode: err.code, statusText: err.details, messages: [] } });
      else resolve({ sent: message, response: { statusCode: 0, statusText: 'OK', messages: [{ data: res, timestamp: Date.now() }] } });
    });
  });
}

async function runGrpc(requests) {
  const runtime = new GrpcScriptRuntime({ runtime: 'quickjs' }); // sandbox-ul implicit "safe" din bru
  const totals = { ok: 0, failed: 0, passed: 0, tests: 0 };
  for (const r of requests) {
    const name = path.relative(COL, r.full).replace(/\.yml$/, '');
    const g = r.doc.grpc || {};
    const scripts = r.doc.runtime?.scripts || [];
    for (const s of scripts.filter((s) => s.type !== 'grpc:after-call-end')) {
      console.log(`  ! ${name}: scriptul ${s.type} nu e suportat de runner si a fost sarit`);
    }
    if (g.methodType && g.methodType !== 'unary') {
      console.log(`✕ ${name}  (doar apelurile unary sunt suportate, nu ${g.methodType})`);
      totals.failed++;
      continue;
    }
    let call;
    try {
      call = await grpcCall(g);
    } catch (e) {
      console.log(`✕ ${name}  (${redact(e.message)})`);
      totals.failed++;
      continue;
    }
    const code = scripts.filter((s) => s.type === 'grpc:after-call-end').map((s) => s.code).join('\n');
    let results = [];
    if (code) {
      try {
        const out = await runtime.runGrpcResponseScript({
          script: code,
          request: { url: g.url, method: g.method, methodType: g.methodType, name: r.doc.info?.name, metadata: [], pathname: r.full },
          response: { ...call.response, metadata: [], trailers: [] },
          sentMessages: [{ data: call.sent }],
          envVariables: {},
          runtimeVariables,
          processEnvVars,
          collectionPath: COL,
          collectionName: collection.info?.name,
          onConsoleLog: (type, args) => console.log(`    [console.${type}] ${redact(JSON.stringify(args))}`)
        });
        if (out.runtimeVariables) Object.assign(runtimeVariables, out.runtimeVariables);
        results = out.results || [];
      } catch (e) {
        if (e.partialResults?.runtimeVariables) Object.assign(runtimeVariables, e.partialResults.runtimeVariables);
        results = [...(e.partialResults?.results || []), { description: 'scriptul a aruncat o eroare', status: 'fail', error: e.message }];
      }
    }
    const failed = results.filter((t) => t.status !== 'pass');
    totals.tests += results.length;
    totals.passed += results.length - failed.length;
    failed.length ? totals.failed++ : totals.ok++;
    const status = call.response.statusCode === 0 ? 'OK' : `${call.response.statusCode} ${call.response.statusText}`;
    console.log(`${failed.length ? '✕' : '✓'} ${name}  (gRPC ${redact(status)})`);
    for (const t of results) {
      console.log(`    ${t.status === 'pass' ? '✓' : '✕'} ${redact(t.description)}`);
      if (t.status !== 'pass') console.log(`        ${redact(t.error)}`);
    }
  }
  return totals;
}

// --- Pasul 2: HTTP, cu bru pe o copie temporara -----------------------------------------------------
const VARS_ENV = 'BRUNO_RUNNER_VARS';
const LOAD_VARS_SCRIPT = [
  '// Adaugat de tools/bruno-runner, doar in copia temporara: variabilele setate de cererile gRPC.',
  `const fromGrpc = JSON.parse(bru.getProcessEnv("${VARS_ENV}") || "{}");`,
  'for (const [name, value] of Object.entries(fromGrpc)) {',
  '  if (bru.getVar(name) === undefined) bru.setVar(name, value);',
  '}'
].join('\n');

function prepareCopy(paths) {
  const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'bruno-runner-'));
  const copy = path.join(tmp, path.basename(COL));
  fs.cpSync(COL, copy, {
    recursive: true,
    filter: (src) => !['.env', '.DS_Store', 'node_modules', '.git'].includes(path.basename(src))
  });
  if (fs.existsSync(envFile)) fs.symlinkSync(envFile, path.join(copy, '.env'));

  // Fisierele .proto din afara colectiei (de exemplu ../a&a_service/auth.proto) raman accesibile.
  const protoPaths = [
    ...(collection.config?.protobuf?.protoFiles || []).map((p) => p.path),
    ...requestsIn(COL).map((r) => r.doc.grpc?.protoFilePath)
  ].filter(Boolean);
  for (const p of new Set(protoPaths)) {
    const link = path.dirname(path.resolve(copy, p));
    const target = path.dirname(path.resolve(COL, p));
    if (!fs.existsSync(link) && fs.existsSync(target)) {
      fs.mkdirSync(path.dirname(link), { recursive: true });
      fs.symlinkSync(target, link);
    }
  }

  // Scriptul care preia variabilele, in folder.yml-ul fiecarui folder de nivel 1 folosit.
  for (const top of new Set(paths.map((p) => p.split(path.sep)[0]))) {
    const folderFile = path.join(copy, top, 'folder.yml');
    if (!fs.existsSync(folderFile)) {
      console.log(`  ! ${top}: cerere HTTP la radacina colectiei, nu primeste variabilele gRPC`);
      continue;
    }
    const folder = yaml.load(fs.readFileSync(folderFile, 'utf8')) || {};
    folder.request ??= {};
    folder.request.scripts ??= [];
    const before = folder.request.scripts.find((s) => s.type === 'before-request');
    if (before) before.code = LOAD_VARS_SCRIPT + '\n' + before.code;
    else folder.request.scripts.unshift({ type: 'before-request', code: LOAD_VARS_SCRIPT });
    fs.writeFileSync(folderFile, yaml.dump(folder, { lineWidth: -1 }));
  }
  return { tmp, copy };
}

function runBru(copy, paths) {
  const cliDir = path.dirname(require.resolve('@usebruno/cli/package.json'));
  const bin = path.join(cliDir, require('@usebruno/cli/package.json').bin.bru);
  return new Promise((resolve) => {
    const child = spawn(process.execPath, [bin, 'run', ...paths, '-r'], {
      cwd: copy,
      env: { ...process.env, [VARS_ENV]: JSON.stringify(runtimeVariables) }
    });
    current = child;
    let pending = '';
    const print = (chunk) => {
      pending += chunk.toString();
      const lines = pending.split('\n');
      pending = lines.pop();
      for (const line of lines) console.log(redact(line));
    };
    child.stdout.on('data', print);
    child.stderr.on('data', print);
    child.on('close', (code) => {
      if (pending) console.log(redact(pending));
      current = null;
      resolve(code ?? 1);
    });
  });
}

// --- Main ---------------------------------------------------------------------------------------------
let current = null;
let tmpDir = null;
const cleanup = () => {
  if (tmpDir) fs.rmSync(tmpDir, { recursive: true, force: true }); // sterge symlink-urile, nu tintele
  tmpDir = null;
  for (const client of clients.values()) client.close();
};
process.on('SIGINT', () => {
  current?.kill('SIGINT');
  cleanup();
  process.exit(130);
});

(async () => {
  let exitCode = 0;
  try {
    const all = requestsIn(COL);
    const grpcRequests = all.filter((r) => r.type === 'grpc');
    const skipped = all.filter((r) => r.type !== 'grpc' && r.type !== 'http');
    for (const r of skipped) console.log(`  ! ${path.relative(COL, r.full)}: tipul ${r.type} nu e suportat, sarit`);

    console.log(`== gRPC (${grpcRequests.length} cereri)\n`);
    const g = await runGrpc(grpcRequests);
    console.log(`\n== gRPC: ${g.ok}/${grpcRequests.length} cereri trec, teste ${g.passed}/${g.tests}\n`);
    if (g.failed) exitCode = 1;

    const paths = httpPaths(COL);
    if (paths.length) {
      console.log(`== HTTP cu bru: ${paths.join(', ')}\n`);
      const prepared = prepareCopy(paths);
      tmpDir = prepared.tmp;
      const code = await runBru(prepared.copy, paths);
      if (code !== 0) exitCode = 1;
    }
  } catch (e) {
    console.error(redact(e.stack || e.message));
    exitCode = 1;
  } finally {
    cleanup();
  }
  console.log(exitCode === 0 ? '\nToata colectia a trecut.' : '\nAu existat esecuri (cod de iesire 1).');
  process.exit(exitCode);
})();
