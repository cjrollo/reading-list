# The built files are the same for every processor, so build them only once.
FROM --platform=$BUILDPLATFORM node:26-alpine AS source
WORKDIR /src
ENV NG_CLI_ANALYTICS=false
COPY package.json package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY . .

# Runs the checks and tests. ./scripts/test.sh uses this stage.
FROM source AS test
CMD ["sh", "-c", "npm run check && npm test"]

FROM source AS build
# Files that only their owner can read on this computer must be readable by nginx.
RUN npm run build && chmod -R a+rX dist

FROM nginxinc/nginx-unprivileged:stable-alpine AS app
COPY --chmod=644 nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /src/dist/web/browser /usr/share/nginx/html
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=4s --start-period=10s --start-interval=1s CMD ["wget", "-qO", "/dev/null", "http://127.0.0.1:8080/"]
