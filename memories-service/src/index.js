import "dotenv/config";
import express from "express";
import cors from "cors";
import cookieParser from "cookie-parser";
import jwt from "jsonwebtoken";
import { PrismaClient } from "@prisma/client";
import { PrismaPg } from "@prisma/adapter-pg";

const adapter = new PrismaPg({
  connectionString: process.env.DATABASE_URL,
});

const prisma = new PrismaClient({ adapter });
const app = express();

app.use(cors({
  origin: process.env.FRONTEND_ORIGIN,
  credentials: true
}));
app.use(express.json({ limit: "2mb" }));
app.use(cookieParser());

function requireAuth(req, res, next) {
  const token = req.cookies.session;

  if (!token) {
    return res.status(401).json({ message: "unauthorized" });
  }

  try {
    req.user = jwt.verify(token, process.env.JWT_SECRET);
    next();
  } catch {
    return res.status(401).json({ message: "invalid session" });
  }
}

app.get("/memories", requireAuth, async (_req, res) => {
  const memories = await prisma.memory.findMany({
    orderBy: { createdAt: "asc" }
  });

  return res.json(memories);
});

app.post("/memories", requireAuth, async (req, res) => {
  const { kind, mediaUrl, mimeType, caption } = req.body;

  if (!kind || !mediaUrl || !mimeType) {
    return res.status(400).json({ message: "kind, mediaUrl and mimeType are required" });
  }

  const memory = await prisma.memory.create({
    data: {
      kind,
      mediaUrl,
      mimeType,
      caption: caption || "",
      signature: req.user.displayName
    }
  });

  return res.status(201).json(memory);
});

app.delete("/memories/:id", requireAuth, async (req, res) => {
  await prisma.memory.delete({
    where: { id: req.params.id }
  });

  return res.json({ ok: true });
});

app.listen(process.env.PORT, () => {
  console.log(`memories-service listening on http://localhost:${process.env.PORT}`);
});