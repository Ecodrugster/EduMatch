module.exports = {
  apps: [
    {
      name: 'edumatch-backend',
      cwd: './backend',
      script: './app',
      interpreter: 'none',
      autorestart: true,
      max_restarts: 10,
      restart_delay: 3000,
      env: {
        GIN_MODE: 'release',
      },
    },
  ],
};
