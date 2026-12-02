<!DOCTYPE html>
<html lang="zh-CN">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>{{.PageTitle}}</title>
  <link rel="stylesheet" href="/static/css/admin.css">
</head>
<body class="admin-body">
  <div class="login-page">
    <div class="login-card">
      <div class="login-head">
        <p class="login-brand">{{.AppName}}</p>
        <p class="login-sub">电商运营管理后台登录</p>
      </div>

      {{if .FlashNotice}}
      <div class="alert alert-notice" role="status">{{.FlashNotice}}</div>
      {{end}}
      {{if .FlashError}}
      <div class="alert alert-error" role="alert">{{.FlashError}}</div>
      {{end}}
      {{if .FormError}}
      <div class="alert alert-error" role="alert">{{.FormError}}</div>
      {{end}}

      <form action="/admin/login" method="post">
        <input type="hidden" name="_csrf" value="{{.CSRFToken}}">
        <input type="hidden" name="next" value="{{.Next}}">

        <div class="form-field">
          <label for="username">管理员账号</label>
          <input id="username" name="username" type="text" value="{{.Username}}" placeholder="请输入管理员账号" autocomplete="username" required autofocus>
        </div>

        <div class="form-field">
          <label for="password">登录密码</label>
          <input id="password" name="password" type="password" placeholder="请输入密码" autocomplete="current-password" required>
        </div>

        <button type="submit" class="btn btn-primary btn-block">登录管理后台</button>
      </form>

      <a href="/" class="login-back">← 返回前台商城</a>
    </div>
  </div>
</body>
</html>
