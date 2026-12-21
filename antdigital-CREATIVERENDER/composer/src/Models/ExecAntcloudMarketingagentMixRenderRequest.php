<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\CREATIVERENDER\Models;

use AlibabaCloud\Tea\Model;

class ExecAntcloudMarketingagentMixRenderRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'scriptTaskId' => 'script_task_id',
        'scriptIndexes' => 'script_indexes',
    ];
    public function validate() {
        Model::validateRequired('scriptTaskId', $this->scriptTaskId, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->authToken) {
            $res['auth_token'] = $this->authToken;
        }
        if (null !== $this->scriptTaskId) {
            $res['script_task_id'] = $this->scriptTaskId;
        }
        if (null !== $this->scriptIndexes) {
            $res['script_indexes'] = $this->scriptIndexes;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return ExecAntcloudMarketingagentMixRenderRequest
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['auth_token'])){
            $model->authToken = $map['auth_token'];
        }
        if(isset($map['script_task_id'])){
            $model->scriptTaskId = $map['script_task_id'];
        }
        if(isset($map['script_indexes'])){
            if(!empty($map['script_indexes'])){
                $model->scriptIndexes = $map['script_indexes'];
            }
        }
        return $model;
    }
    // OAuth模式下的授权token
    /**
     * @var string
     */
    public $authToken;

    // 已完成的脚本任务 ID
    /**
     * @var string
     */
    public $scriptTaskId;

    // 要出片的脚本序号，从 1 开始、不可重复且必须存在于脚本快照；不传为全量出片
    /**
     * @var int[]
     */
    public $scriptIndexes;

}
