<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\IOTAGENT\Models;

use AlibabaCloud\Tea\Model;

class UpdateBlockchainBotIotagentTaskRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'productInstanceId' => 'product_instance_id',
        'taskId' => 'task_id',
        'title' => 'title',
        'content' => 'content',
        'cronExpr' => 'cron_expr',
        'fireAt' => 'fire_at',
        'enabled' => 'enabled',
    ];
    public function validate() {
        Model::validateRequired('taskId', $this->taskId, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->authToken) {
            $res['auth_token'] = $this->authToken;
        }
        if (null !== $this->productInstanceId) {
            $res['product_instance_id'] = $this->productInstanceId;
        }
        if (null !== $this->taskId) {
            $res['task_id'] = $this->taskId;
        }
        if (null !== $this->title) {
            $res['title'] = $this->title;
        }
        if (null !== $this->content) {
            $res['content'] = $this->content;
        }
        if (null !== $this->cronExpr) {
            $res['cron_expr'] = $this->cronExpr;
        }
        if (null !== $this->fireAt) {
            $res['fire_at'] = $this->fireAt;
        }
        if (null !== $this->enabled) {
            $res['enabled'] = $this->enabled;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return UpdateBlockchainBotIotagentTaskRequest
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['auth_token'])){
            $model->authToken = $map['auth_token'];
        }
        if(isset($map['product_instance_id'])){
            $model->productInstanceId = $map['product_instance_id'];
        }
        if(isset($map['task_id'])){
            $model->taskId = $map['task_id'];
        }
        if(isset($map['title'])){
            $model->title = $map['title'];
        }
        if(isset($map['content'])){
            $model->content = $map['content'];
        }
        if(isset($map['cron_expr'])){
            $model->cronExpr = $map['cron_expr'];
        }
        if(isset($map['fire_at'])){
            $model->fireAt = $map['fire_at'];
        }
        if(isset($map['enabled'])){
            $model->enabled = $map['enabled'];
        }
        return $model;
    }
    // OAuth模式下的授权token
    /**
     * @var string
     */
    public $authToken;

    /**
     * @var string
     */
    public $productInstanceId;

    // 任务 ID（对话轨迹或 task.list 获取）
    /**
     * @var string
     */
    public $taskId;

    // 新标题；省略不修改
    /**
     * @var string
     */
    public $title;

    // 新内容（提醒事项文本）；省略不修改
    /**
     * @var string
     */
    public $content;

    // 新 cron 表达式（仅 CRON 周期任务可改，6 位 quartz 格式）；省略不修改
    /**
     * @var string
     */
    public $cronExpr;

    // 新一次性触发时间（仅 AT 一次性任务可改，ISO-8601）；省略不修改
    /**
     * @var string
     */
    public $fireAt;

    // 启停：true 恢复调度 / false 暂停；省略不改启停状态
    /**
     * @var string
     */
    public $enabled;

}
