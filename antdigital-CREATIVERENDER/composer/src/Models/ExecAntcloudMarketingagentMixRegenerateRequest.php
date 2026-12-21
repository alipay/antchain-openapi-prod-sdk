<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\CREATIVERENDER\Models;

use AlibabaCloud\Tea\Model;

class ExecAntcloudMarketingagentMixRegenerateRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'scriptTaskId' => 'script_task_id',
        'regenScope' => 'regen_scope',
        'scriptIndexes' => 'script_indexes',
        'optimizationDirection' => 'optimization_direction',
        'prompt' => 'prompt',
    ];
    public function validate() {
        Model::validateRequired('scriptTaskId', $this->scriptTaskId, true);
        Model::validateRequired('regenScope', $this->regenScope, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->authToken) {
            $res['auth_token'] = $this->authToken;
        }
        if (null !== $this->scriptTaskId) {
            $res['script_task_id'] = $this->scriptTaskId;
        }
        if (null !== $this->regenScope) {
            $res['regen_scope'] = $this->regenScope;
        }
        if (null !== $this->scriptIndexes) {
            $res['script_indexes'] = $this->scriptIndexes;
        }
        if (null !== $this->optimizationDirection) {
            $res['optimization_direction'] = $this->optimizationDirection;
        }
        if (null !== $this->prompt) {
            $res['prompt'] = $this->prompt;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return ExecAntcloudMarketingagentMixRegenerateRequest
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['auth_token'])){
            $model->authToken = $map['auth_token'];
        }
        if(isset($map['script_task_id'])){
            $model->scriptTaskId = $map['script_task_id'];
        }
        if(isset($map['regen_scope'])){
            $model->regenScope = $map['regen_scope'];
        }
        if(isset($map['script_indexes'])){
            if(!empty($map['script_indexes'])){
                $model->scriptIndexes = $map['script_indexes'];
            }
        }
        if(isset($map['optimization_direction'])){
            $model->optimizationDirection = $map['optimization_direction'];
        }
        if(isset($map['prompt'])){
            $model->prompt = $map['prompt'];
        }
        return $model;
    }
    // OAuth模式下的授权token
    /**
     * @var string
     */
    public $authToken;

    // 作为基底的脚本任务 ID；须为当前最新已完成脚本
    /**
     * @var string
     */
    public $scriptTaskId;

    // all（全部重写）/ partial（局部重写）
    /**
     * @var string
     */
    public $regenScope;

    // partial 时必填，从 1 开始、不可重复，且必须存在于脚本快照；all 时不能传
    /**
     * @var int[]
     */
    public $scriptIndexes;

    // 重写方向，例如“更强调价格优势，节奏更快”
    /**
     * @var string
     */
    public $optimizationDirection;

    // 新的主题描述；不传沿用基底脚本的主题
    /**
     * @var string
     */
    public $prompt;

}
