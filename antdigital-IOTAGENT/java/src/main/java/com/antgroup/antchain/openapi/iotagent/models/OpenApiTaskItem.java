// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class OpenApiTaskItem extends TeaModel {
    // 任务 ID
    /**
     * <strong>example:</strong>
     * <p>task-8f3a2c</p>
     */
    @NameInMap("task_id")
    @Validation(required = true)
    public String taskId;

    // 业务幂等键；同一指令重复发起不重复注册
    /**
     * <strong>example:</strong>
     * <p>remind-medicine-0800</p>
     */
    @NameInMap("business_key")
    public String businessKey;

    // 任务标题
    /**
     * <strong>example:</strong>
     * <p>吃药提醒</p>
     */
    @NameInMap("title")
    @Validation(required = true)
    public String title;

    // 任务类型（对话内注册的提醒类为 SCHEDULE_REMINDER）
    /**
     * <strong>example:</strong>
     * <p>SCHEDULE_REMINDER</p>
     */
    @NameInMap("task_type")
    @Validation(required = true)
    public String taskType;

    // 任务状态：ACTIVE/PAUSED/CANCELLED
    /**
     * <strong>example:</strong>
     * <p>ACTIVE</p>
     */
    @NameInMap("status")
    @Validation(required = true)
    public String status;

    // 触发类型：CRON 周期 / AT 一次性
    /**
     * <strong>example:</strong>
     * <p>CRON</p>
     */
    @NameInMap("trigger_type")
    @Validation(required = true)
    public String triggerType;

    // cron 表达式（CRON 任务，6 位 quartz 格式；AT 任务为空）
    /**
     * <strong>example:</strong>
     * <p>0 0 20 * * ?</p>
     */
    @NameInMap("cron_expr")
    public String cronExpr;

    // 一次性触发时间（AT 任务，ISO-8601；CRON 任务为空）
    /**
     * <strong>example:</strong>
     * <p>2026-11-28T08:00:00+08:00</p>
     */
    @NameInMap("fire_at")
    public String fireAt;

    // 下次触发时间（ISO-8601；已暂停/取消为空）
    /**
     * <strong>example:</strong>
     * <p>2026-11-27T20:00:00+08:00</p>
     */
    @NameInMap("next_fire_at")
    public String nextFireAt;

    // 任务过期时间（ISO-8601，可空）
    /**
     * <strong>example:</strong>
     * <p>2026-12-31T23:59:59+08:00</p>
     */
    @NameInMap("expire_at")
    public String expireAt;

    public static OpenApiTaskItem build(java.util.Map<String, ?> map) throws Exception {
        OpenApiTaskItem self = new OpenApiTaskItem();
        return TeaModel.build(map, self);
    }

    public OpenApiTaskItem setTaskId(String taskId) {
        this.taskId = taskId;
        return this;
    }
    public String getTaskId() {
        return this.taskId;
    }

    public OpenApiTaskItem setBusinessKey(String businessKey) {
        this.businessKey = businessKey;
        return this;
    }
    public String getBusinessKey() {
        return this.businessKey;
    }

    public OpenApiTaskItem setTitle(String title) {
        this.title = title;
        return this;
    }
    public String getTitle() {
        return this.title;
    }

    public OpenApiTaskItem setTaskType(String taskType) {
        this.taskType = taskType;
        return this;
    }
    public String getTaskType() {
        return this.taskType;
    }

    public OpenApiTaskItem setStatus(String status) {
        this.status = status;
        return this;
    }
    public String getStatus() {
        return this.status;
    }

    public OpenApiTaskItem setTriggerType(String triggerType) {
        this.triggerType = triggerType;
        return this;
    }
    public String getTriggerType() {
        return this.triggerType;
    }

    public OpenApiTaskItem setCronExpr(String cronExpr) {
        this.cronExpr = cronExpr;
        return this;
    }
    public String getCronExpr() {
        return this.cronExpr;
    }

    public OpenApiTaskItem setFireAt(String fireAt) {
        this.fireAt = fireAt;
        return this;
    }
    public String getFireAt() {
        return this.fireAt;
    }

    public OpenApiTaskItem setNextFireAt(String nextFireAt) {
        this.nextFireAt = nextFireAt;
        return this;
    }
    public String getNextFireAt() {
        return this.nextFireAt;
    }

    public OpenApiTaskItem setExpireAt(String expireAt) {
        this.expireAt = expireAt;
        return this;
    }
    public String getExpireAt() {
        return this.expireAt;
    }

}
