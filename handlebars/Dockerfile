FROM node:22-alpine
WORKDIR /app
COPY package.json .
RUN npm install --omit=dev --quiet
COPY app.js .
EXPOSE 8080
CMD ["node", "app.js"]
