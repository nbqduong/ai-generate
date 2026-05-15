Let create a Udemy-like marketplace. We should clone the Udemy:
- Frontend: Using the Nuxt.js. The design of frontend let refer to Udemy
- Backend: Build with go
- Database: Using postreSQL and Redis
- Video pipleline/storage will implement later
- Payment logic implement later

For each logic needed implement later, just need to create adapter for plug the implement method later, we can use simple text to demonstrate now.
For system structure, each part (backend, frontend built with docker and docker compose, don't rely on the system for build and deploy process), I put the template Dockerfiles in current project, you can refer and modify it.
For launch and test, I just want to type "task launch", "task launch dev" and "task test", it will automatically build and run all I needed.