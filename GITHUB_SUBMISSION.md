# Publish this project to a public GitHub repository

1. Sign in to GitHub and create a **new repository** named `school-app`.
2. Set visibility to **Public**.
3. Do not add a README, `.gitignore`, or license on GitHub (this project already includes files).
4. Open a terminal in the `school-app` project folder and run:

```bash
git init
git add .
git commit -m "Complete Go school management app for tutorial sections 12 and 13"
git branch -M main
git remote add origin https://github.com/YOUR_GITHUB_USERNAME/school-app.git
git push -u origin main
```

5. Replace `YOUR_GITHUB_USERNAME` with your GitHub username.
6. Open the repository page and check that the files are visible and the repository is marked **Public**.
7. Submit this URL in the assignment:

```text
https://github.com/YOUR_GITHUB_USERNAME/school-app
```

Never upload `.env`, database passwords, API keys, or personal credentials. The provided `.gitignore`
excludes `.env`; check the staged files before pushing with `git status`.
