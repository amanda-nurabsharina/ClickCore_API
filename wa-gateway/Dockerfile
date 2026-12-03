FROM node:20-slim

WORKDIR /app
COPY package*.json ./
RUN npm install --omit=dev --no-audit

COPY . .
RUN mkdir -p /app/sessions

EXPOSE 5001
ENV PORT=5001
ENV NODE_ENV=production

CMD ["node", "server.js"]
