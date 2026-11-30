// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class UpdateBlockchainBotIotagentTaskRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 任务 ID（对话轨迹或 task.list 获取）
    @NameInMap("task_id")
    @Validation(required = true)
    public String taskId;

    // 新标题；省略不修改
    @NameInMap("title")
    public String title;

    // 新内容（提醒事项文本）；省略不修改
    @NameInMap("content")
    public String content;

    // 新 cron 表达式（仅 CRON 周期任务可改，6 位 quartz 格式）；省略不修改
    @NameInMap("cron_expr")
    public String cronExpr;

    // 新一次性触发时间（仅 AT 一次性任务可改，ISO-8601）；省略不修改
    @NameInMap("fire_at")
    public String fireAt;

    // 启停：true 恢复调度 / false 暂停；省略不改启停状态
    @NameInMap("enabled")
    public String enabled;

    public static UpdateBlockchainBotIotagentTaskRequest build(java.util.Map<String, ?> map) throws Exception {
        UpdateBlockchainBotIotagentTaskRequest self = new UpdateBlockchainBotIotagentTaskRequest();
        return TeaModel.build(map, self);
    }

    public UpdateBlockchainBotIotagentTaskRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public UpdateBlockchainBotIotagentTaskRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public UpdateBlockchainBotIotagentTaskRequest setTaskId(String taskId) {
        this.taskId = taskId;
        return this;
    }
    public String getTaskId() {
        return this.taskId;
    }

    public UpdateBlockchainBotIotagentTaskRequest setTitle(String title) {
        this.title = title;
        return this;
    }
    public String getTitle() {
        return this.title;
    }

    public UpdateBlockchainBotIotagentTaskRequest setContent(String content) {
        this.content = content;
        return this;
    }
    public String getContent() {
        return this.content;
    }

    public UpdateBlockchainBotIotagentTaskRequest setCronExpr(String cronExpr) {
        this.cronExpr = cronExpr;
        return this;
    }
    public String getCronExpr() {
        return this.cronExpr;
    }

    public UpdateBlockchainBotIotagentTaskRequest setFireAt(String fireAt) {
        this.fireAt = fireAt;
        return this;
    }
    public String getFireAt() {
        return this.fireAt;
    }

    public UpdateBlockchainBotIotagentTaskRequest setEnabled(String enabled) {
        this.enabled = enabled;
        return this;
    }
    public String getEnabled() {
        return this.enabled;
    }

}
