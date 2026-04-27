-- CreateTable
CREATE TABLE "Memory" (
    "id" TEXT NOT NULL,
    "kind" TEXT NOT NULL,
    "mediaUrl" TEXT NOT NULL,
    "mimeType" TEXT NOT NULL,
    "caption" TEXT NOT NULL,
    "signature" TEXT NOT NULL,
    "createdAt" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updatedAt" TIMESTAMP(3) NOT NULL,

    CONSTRAINT "Memory_pkey" PRIMARY KEY ("id")
);
