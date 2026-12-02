<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\IOTAGENT\Models;

use AlibabaCloud\Tea\Model;

class OpenApiTaskItem extends Model {
    protected $_name = [
        'taskId' => 'task_id',
        'businessKey' => 'business_key',
        'title' => 'title',
        'taskType' => 'task_type',
        'status' => 'status',
        'triggerType' => 'trigger_type',
        'cronExpr' => 'cron_expr',
        'fireAt' => 'fire_at',
        'nextFireAt' => 'next_fire_at',
        'expireAt' => 'expire_at',
    ];
    public function validate() {
        Model::validateRequired('taskId', $this->taskId, true);
        Model::validateRequired('title', $this->title, true);
        Model::validateRequired('taskType', $this->taskType, true);
        Model::validateRequired('status', $this->status, true);
        Model::validateRequired('triggerType', $this->triggerType, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->taskId) {
            $res['task_id'] = $this->taskId;
        }
        if (null !== $this->businessKey) {
            $res['business_key'] = $this->businessKey;
        }
        if (null !== $this->title) {
            $res['title'] = $this->title;
        }
        if (null !== $this->taskType) {
            $res['task_type'] = $this->taskType;
        }
        if (null !== $this->status) {
            $res['status'] = $this->status;
        }
        if (null !== $this->triggerType) {
            $res['trigger_type'] = $this->triggerType;
        }
        if (null !== $this->cronExpr) {
            $res['cron_expr'] = $this->cronExpr;
        }
        if (null !== $this->fireAt) {
            $res['fire_at'] = $this->fireAt;
        }
        if (null !== $this->nextFireAt) {
            $res['next_fire_at'] = $this->nextFireAt;
        }
        if (null !== $this->expireAt) {
            $res['expire_at'] = $this->expireAt;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return OpenApiTaskItem
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['task_id'])){
            $model->taskId = $map['task_id'];
        }
        if(isset($map['business_key'])){
            $model->businessKey = $map['business_key'];
        }
        if(isset($map['title'])){
            $model->title = $map['title'];
        }
        if(isset($map['task_type'])){
            $model->taskType = $map['task_type'];
        }
        if(isset($map['status'])){
            $model->status = $map['status'];
        }
        if(isset($map['trigger_type'])){
            $model->triggerType = $map['trigger_type'];
        }
        if(isset($map['cron_expr'])){
            $model->cronExpr = $map['cron_expr'];
        }
        if(isset($map['fire_at'])){
            $model->fireAt = $map['fire_at'];
        }
        if(isset($map['next_fire_at'])){
            $model->nextFireAt = $map['next_fire_at'];
        }
        if(isset($map['expire_at'])){
            $model->expireAt = $map['expire_at'];
        }
        return $model;
    }
    // 任务 ID
    /**
     * @example task-8f3a2c
     * @var string
     */
    public $taskId;

    // 业务幂等键；同一指令重复发起不重复注册
    /**
     * @example remind-medicine-0800
     * @var string
     */
    public $businessKey;

    // 任务标题
    /**
     * @example 吃药提醒
     * @var string
     */
    public $title;

    // 任务类型（对话内注册的提醒类为 SCHEDULE_REMINDER）
    /**
     * @example SCHEDULE_REMINDER
     * @var string
     */
    public $taskType;

    // 任务状态：ACTIVE/PAUSED/CANCELLED
    /**
     * @example ACTIVE
     * @var string
     */
    public $status;

    // 触发类型：CRON 周期 / AT 一次性
    /**
     * @example CRON
     * @var string
     */
    public $triggerType;

    // cron 表达式（CRON 任务，6 位 quartz 格式；AT 任务为空）
    /**
     * @example 0 0 20 * * ?
     * @var string
     */
    public $cronExpr;

    // 一次性触发时间（AT 任务，ISO-8601；CRON 任务为空）
    /**
     * @example 2026-11-28T08:00:00+08:00
     * @var string
     */
    public $fireAt;

    // 下次触发时间（ISO-8601；已暂停/取消为空）
    /**
     * @example 2026-11-27T20:00:00+08:00
     * @var string
     */
    public $nextFireAt;

    // 任务过期时间（ISO-8601，可空）
    /**
     * @example 2026-12-31T23:59:59+08:00
     * @var string
     */
    public $expireAt;

}
