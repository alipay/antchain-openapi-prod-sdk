<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\CREATIVERENDER\Models;

use AlibabaCloud\Tea\Model;

class QueryAntcloudMarketingagentCreativeMaterialtemplateRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'taskId' => 'task_id',
    ];
    public function validate() {
        Model::validateRequired('taskId', $this->taskId, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->authToken) {
            $res['auth_token'] = $this->authToken;
        }
        if (null !== $this->taskId) {
            $res['task_id'] = $this->taskId;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return QueryAntcloudMarketingagentCreativeMaterialtemplateRequest
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['auth_token'])){
            $model->authToken = $map['auth_token'];
        }
        if(isset($map['task_id'])){
            $model->taskId = $map['task_id'];
        }
        return $model;
    }
    // OAuth模式下的授权token
    /**
     * @var string
     */
    public $authToken;

    // 模板上传接口 antcloud.marketingagent.creative.materialtemplate.push 受理视频 AI 解析后返回的任务 ID。仅原发起用户在同一租户下可查询。任务不存在、无权访问或来源不符时统一返回 NOT_FOUND。
    /**
     * @var string
     */
    public $taskId;

}
