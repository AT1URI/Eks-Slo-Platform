# Frontend (`eks-slo-frontend`)

React SPA for `eks-slo-platform`, served in production behind `nginxinc/nginx-unprivileged:1.27-alpine` on port `8080` with `/api` proxied to the Flask backend service.

## Local Development

```bash
npm ci
npm install --no-save @tailwindcss/forms
REACT_APP_API_URL=http://localhost:8000/api npm start
```
