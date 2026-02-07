# Gitee Release 配置指南

## 📦 使用 Gitee Release 分发应用更新

### 一、创建 Gitee 仓库

1. 登录 [Gitee](https://gitee.com)
2. 点击右上角 `+` → `新建仓库`
3. 填写仓库信息：
   - **仓库名称**：`flight-sage-releases`（推荐）
   - **介绍**：Flight Sage 应用发布仓库
   - **是否开源**：选择「公开」（私有仓库Release链接无法公开访问）
4. 点击「创建」

---

### 二、创建 Release 并上传 APK

1. 进入仓库页面
2. 点击顶部导航栏「**发行版**」标签
3. 点击「**创建新发行版**」或「**发布新版本**」
4. 填写发行版信息：
   - **Tag 版本**：`v1.0.0`（示例）
   - **发行版标题**：`Flight Sage v1.0.0`
   - **发行说明**：版本更新内容
5. **上传文件**：
   - 点击「选择文件」或拖拽APK文件
   - 文件名示例：`flight-sage-v1.0.0.apk`
6. 点击「**发布**」

---

### 三、获取下载直链

发布成功后，在发行版页面找到上传的APK文件，**右键点击文件名** → **复制链接地址**

直链格式如下：
```
https://gitee.com/您的用户名/flight-sage-releases/releases/download/v1.0.0/flight-sage-v1.0.0.apk
```

**验证方法**：将链接粘贴到浏览器地址栏，应该**直接开始下载APK文件**。

---

### 四、更新数据库配置

修改数据库 `app_version` 表中的 `download_url` 字段为刚才获取的直链：

```sql
UPDATE app_version 
SET download_url = 'https://gitee.com/您的用户名/flight-sage-releases/releases/download/v1.0.0/flight-sage-v1.0.0.apk'
WHERE platform = 'android';
```

---

### 五、测试更新流程

1. 确保后端服务正在运行（`go run main.go`）
2. 在应用中点击「检查更新」
3. 如果有新版本，点击「立即更新」
4. 应用内会显示下载进度（每10%更新一次）
5. 下载完成后自动弹出安装提示

---

## 🔧 优化建议

### 下载进度显示
当前实现会在控制台输出详细进度信息（包括速度、已下载大小），每10%更新一次Loading文字。

如需**更精美的进度条UI**，建议：
1. 创建自定义下载弹窗组件
2. 使用`<progress>`组件显示进度条
3. 实时显示下载速度和剩余时间

### 版本号管理
建议在 `app_version` 表中始终维护最新版本信息：
- `version`: 版本名称（如 `1.0.1`）
- `build_number`: 版本号（如 `2`，必须递增）
- `download_url`: Gitee Release 直链

---

## ⚠️ 注意事项

1. **仓库必须公开**：私有仓库的Release下载链接需要登录才能访问
2. **文件大小限制**：Gitee单个文件最大100MB（APK一般不超过此限制）
3. **下载速度**：Gitee服务器在国内，下载速度快且稳定
4. **版本号递增**：确保新版本的 `build_number` 大于旧版本，否则不会提示更新

---

## 📝 版本发布流程（快速参考）

每次发布新版本时：

1. 打包新APK（`npm run build:app`）
2. 在Gitee创建新Release（Tag递增，如 v1.0.1）
3. 上传APK文件
4. 复制下载直链
5. 更新数据库 `app_version` 表
6. 测试更新流程

---

**完成以上配置后，用户即可在应用内无缝下载并安装更新！** 🎉
