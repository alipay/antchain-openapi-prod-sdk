<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\IOTAGENT\Models;

use AlibabaCloud\Tea\Model;

class TurnUsageModelCall extends Model {
    protected $_name = [
        'modelCallId' => 'model_call_id',
        'model' => 'model',
        'status' => 'status',
        'inputTokens' => 'input_tokens',
        'outputTokens' => 'output_tokens',
        'totalTokens' => 'total_tokens',
        'reasoningTokens' => 'reasoning_tokens',
        'cachedReadTokens' => 'cached_read_tokens',
        'cachedWriteTokens' => 'cached_write_tokens',
        'modelDurationMs' => 'model_duration_ms',
    ];
    public function validate() {
        Model::validateRequired('modelCallId', $this->modelCallId, true);
        Model::validateRequired('status', $this->status, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->modelCallId) {
            $res['model_call_id'] = $this->modelCallId;
        }
        if (null !== $this->model) {
            $res['model'] = $this->model;
        }
        if (null !== $this->status) {
            $res['status'] = $this->status;
        }
        if (null !== $this->inputTokens) {
            $res['input_tokens'] = $this->inputTokens;
        }
        if (null !== $this->outputTokens) {
            $res['output_tokens'] = $this->outputTokens;
        }
        if (null !== $this->totalTokens) {
            $res['total_tokens'] = $this->totalTokens;
        }
        if (null !== $this->reasoningTokens) {
            $res['reasoning_tokens'] = $this->reasoningTokens;
        }
        if (null !== $this->cachedReadTokens) {
            $res['cached_read_tokens'] = $this->cachedReadTokens;
        }
        if (null !== $this->cachedWriteTokens) {
            $res['cached_write_tokens'] = $this->cachedWriteTokens;
        }
        if (null !== $this->modelDurationMs) {
            $res['model_duration_ms'] = $this->modelDurationMs;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return TurnUsageModelCall
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['model_call_id'])){
            $model->modelCallId = $map['model_call_id'];
        }
        if(isset($map['model'])){
            $model->model = $map['model'];
        }
        if(isset($map['status'])){
            $model->status = $map['status'];
        }
        if(isset($map['input_tokens'])){
            $model->inputTokens = $map['input_tokens'];
        }
        if(isset($map['output_tokens'])){
            $model->outputTokens = $map['output_tokens'];
        }
        if(isset($map['total_tokens'])){
            $model->totalTokens = $map['total_tokens'];
        }
        if(isset($map['reasoning_tokens'])){
            $model->reasoningTokens = $map['reasoning_tokens'];
        }
        if(isset($map['cached_read_tokens'])){
            $model->cachedReadTokens = $map['cached_read_tokens'];
        }
        if(isset($map['cached_write_tokens'])){
            $model->cachedWriteTokens = $map['cached_write_tokens'];
        }
        if(isset($map['model_duration_ms'])){
            $model->modelDurationMs = $map['model_duration_ms'];
        }
        return $model;
    }
    // 模型调用唯一标识，用于对账
    /**
     * @example undefined
     * @var string
     */
    public $modelCallId;

    // 模型名
    /**
     * @example undefined
     * @var string
     */
    public $model;

    // 调用执行状态：COMPLETED/FAILED/CANCELLED/UNKNOWN，不决定是否计费
    /**
     * @example undefined
     * @var string
     */
    public $status;

    // 输入 token
    /**
     * @example undefined
     * @var int
     */
    public $inputTokens;

    // 输出 token
    /**
     * @example undefined
     * @var int
     */
    public $outputTokens;

    // token 总量
    /**
     * @example undefined
     * @var int
     */
    public $totalTokens;

    // 推理 token；未知不返回
    /**
     * @example undefined
     * @var int
     */
    public $reasoningTokens;

    // 缓存命中 token；未知不返回
    /**
     * @example undefined
     * @var int
     */
    public $cachedReadTokens;

    // 缓存写入 token；未知不返回
    /**
     * @example undefined
     * @var int
     */
    public $cachedWriteTokens;

    // 本次模型调用耗时（毫秒）
    /**
     * @example undefined
     * @var int
     */
    public $modelDurationMs;

}
