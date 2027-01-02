// Schema colectiilor mongodb
// Ruleaza automat o singura data, la prima pornire a containerului dupa 01-create-users.js


const dbName = process.env.MONGO_DB_NAME;
if (!dbName) {
  throw new Error("Lipseste variabila de mediu MONGO_DB_NAME");
}
const projectDb = db.getSiblingDB(dbName);

// Fragmente refolosite in scheme.
const objectIdList = { bsonType: "array", items: { bsonType: "objectId" } };
const nonEmptyString = { bsonType: "string", minLength: 1 };
const absolutePath = { bsonType: "string", pattern: "^/" }; // SP: "format cale absoluta"


const collections = {
  // Tabelul  users, _id(mongodb id ), id_user_grpc, userName, id_comp_clust
  users: { 
    schema: {
      bsonType: "object",
      required: ["id_user_grpc", "userName"], // sunt oblogatorii 
      additionalProperties: false, // nu mai puteam adauga alte campuri in document decat cele din properties
      properties: {
        _id: { bsonType: "objectId" },
        id_user_grpc: {
          bsonType: "string",
          pattern: "^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$",
        },
        userName: nonEmptyString,
        id_comp_clust: {
          bsonType: "array",
          items: {
            bsonType: "object",
            required: ["id", "tip"],
            additionalProperties: false,
            properties: {
              id: { bsonType: "objectId" },
              tip: { enum: ["calculator", "cluster"] },
            },
          },
        },
      },
    },
    indexes: [{ key: { id_user_grpc: 1 }, options: { name: "id_user_grpc", unique: true } }],
    // cream o lista in care mongodb cauta dupa id_user_grpc in ordine crescatoare
  },

  // Tabelul computers 
  computers: {
    schema: {
      bsonType: "object",
      required: ["IP"],
      additionalProperties: false,
      properties: {
        _id: { bsonType: "objectId" },
        IP: nonEmptyString,
        hostname: nonEmptyString, 
        id_script: objectIdList,
        id_users: objectIdList,
      },
    },
    indexes: [
      { key: { IP: 1 },
       options: { name: "IP", unique: true }
      },
      {
        key: { hostname: 1 },
        options: { name: "hostname", unique: true, partialFilterExpression: { hostname: { $exists: true } } }, 
        // conditia de unicitate este scrisa asa deoarece 
        // atunci cand hostname-ul exista acesta ar trebuei sa fie unic 
      },
      
      { key: { id_users: 1 },
        options: { name: "id_users" }
        //este creat un index ptr users in computers deoarece vrem
        //in care vrem sa stergem un user, pentru optimezare stergerii
      },
    ],
  },

  //Tabelul clusters
  clusters: {
    schema: {
      bsonType: "object",
      required: ["nume"],
      additionalProperties: false,
      properties: {
        _id: { bsonType: "objectId" },
        nume: nonEmptyString,
        id_comp: objectIdList,
        id_users: objectIdList,
      },
    },
    indexes: [
      { key: { nume: 1 }, options: { name: "nume", unique: true } },
      
      { key: { id_comp: 1 }, options: { name: "id_comp" } },
      { key: { id_users: 1 }, options: { name: "id_users" } },
    ],
  },

  //Tabelul tasks
  tasks: {
    schema: {
      bsonType: "object",
      required: ["id_user", "id_script", "target"],
      additionalProperties: false,
      properties: {
        _id: { bsonType: "objectId" },
        id_user: { bsonType: "objectId" },
        id_script: { bsonType: "objectId" },
        target: {
          bsonType: "object",
          required: ["tip", "id"],
          additionalProperties: false,
          properties: {
            tip: { enum: ["calculator", "cluster"] },
            id: { bsonType: "objectId" },
          },
        },
        date: { bsonType: "date" },
        state: { enum: ["pending", "active", "finished"] },
        status: { bsonType: "string" },
        message: { bsonType: "string" },
        results: { bsonType: "array", items: { bsonType: "object" } }, 
        notification: { bsonType: "bool" },
      },
    },
    indexes: [
      //se sorteza dupa id-ul utilizatorului si in caz de egalitate 
      //al id-urilor se sorteaza dupa id-ul task-ului
      { key: { id_user: 1, _id: 1 }, options: { name: "id_user" } },
      { key: { state: 1 }, options: { name: "state" } },
    ],
  },

  // Tabelul scripts
  scripts: {
    schema: {
      bsonType: "object",
      required: ["name", "store_path", "store_comp"],
      additionalProperties: false,
      properties: {
        _id: { bsonType: "objectId" },
        name: nonEmptyString,
        store_path: absolutePath,
        store_comp: absolutePath,
        is_active: { bsonType: "bool" }, 
      },
    },
    indexes: [],
  },
};

const existing = projectDb.getCollectionNames();
for (const [name, spec] of Object.entries(collections)) {
  // strict + error orice insert sau update care nu respecta schema e refuzat.
  const validation = {
    validator: { $jsonSchema: spec.schema },
    validationLevel: "strict",
    validationAction: "error",
  };
  if (existing.includes(name)) {
    projectDb.runCommand({ collMod: name, ...validation }); // actualizeaza regulile 
  } else {
    projectDb.createCollection(name, validation); // creeaza colectia
  }
  for (const index of spec.indexes) {
    projectDb.getCollection(name).createIndex(index.key, index.options);// se creeaza indecsi pentru colectii 
  }
  print(`Colectia ${name}: schema si ${spec.indexes.length} indexuri.`);
}
