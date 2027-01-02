const env = process.env;

const fs = require("fs");
// functie pentru citirea variabilor din older secret din docker

function secret(name) {
  const path = env[name + "_FILE"];
  return path ? fs.readFileSync(path, "utf8").replace(/\n+$/, "") : env[name];
}

const required = [
  "MONGO_DB_NAME",
  "MONGO_USER_ADMIN_USERNAME", "MONGO_USER_ADMIN_PASSWORD",
  "MONGO_DB_OWNER_USERNAME", "MONGO_DB_OWNER_PASSWORD",
  "MONGO_APP_USERNAME", "MONGO_APP_PASSWORD",
];
const missing = required.filter((name) => !secret(name));

if (missing.length > 0) {
  throw new Error("Lipsesc variabilele de mediu: " + missing.join(", "));
}

// cream user-ul admin pentru baza de date mongodb
db.getSiblingDB("admin").createUser({
  user: env.MONGO_USER_ADMIN_USERNAME,
  pwd: secret("MONGO_USER_ADMIN_PASSWORD"),
  roles: [{ role: "userAdminAnyDatabase", db: "admin" }],
});


const projectDb = db.getSiblingDB(env.MONGO_DB_NAME);

// cream user-ul owner asupra pentru baza de date mongodb
projectDb.createUser({
  user: env.MONGO_DB_OWNER_USERNAME,
  pwd: secret("MONGO_DB_OWNER_PASSWORD"),
  roles: [{ role: "dbOwner", db: env.MONGO_DB_NAME }],
});

//cream user-ul clinet pentru baza de date mongodb, acesta este reprezentat in principal de catre servciile go 
//job-managemt si job-status
projectDb.createUser({
  user: env.MONGO_APP_USERNAME,
  pwd: secret("MONGO_APP_PASSWORD"),
  roles: [{ role: "readWrite", db: env.MONGO_DB_NAME }],
});
