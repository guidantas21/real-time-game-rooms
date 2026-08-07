# Runs the Lovable interface with its Vite development server for local use.
FROM node:22-alpine

WORKDIR /app

COPY package.json bun.lock ./
RUN npm install --no-audit --no-fund

COPY . ./

EXPOSE 8080

CMD ["npm", "run", "dev", "--", "--host", "0.0.0.0"]
