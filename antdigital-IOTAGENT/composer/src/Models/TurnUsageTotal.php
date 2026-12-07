<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\IOTAGENT\Models;

use AlibabaCloud\Tea\Model;

class TurnUsageTotal extends Model {
    protected $_name = [
        'inputTokens' => 'input_tokens',
        'outputTokens' => 'output_tokens',
        'totalTokens' => 'total_tokens',
        'reasoningTokens' => 'reasoning_tokens',
        'cachedReadTokens' => 'cached_read_tokens',
        'cachedWriteTokens' => 'cached_write_tokens',
    ];
    public function validate() {
        Model::validateRequired('inputTokens', $this->inputTokens, true);
        Model::validateRequired('outputTokens', $this->outputTokens, true);
        Model::validateRequired('totalTokens', $this->totalTokens, true);
    }
    public function toMap() {
        $res = [];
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
        return $res;
    }
    /**
     * @param array $map
     * @return TurnUsageTotal
     */
    public static function fromMap($map = []) {
        $model = new self();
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
        return $model;
    }
    // 输入 token 合计
    /**
     * @example undefined
     * @var int
     */
    public $inputTokens;

    // 输出 token 合计
    /**
     * @example undefined
     * @var int
     */
    public $outputTokens;

    // token 总量合计
    /**
     * @example undefined
     * @var int
     */
    public $totalTokens;

    // 推理 token；口径未知时不返回，不代表 0
    /**
     * @example undefined
     * @var int
     */
    public $reasoningTokens;

    // 缓存命中 token；口径未知时不返回
    /**
     * @example undefined
     * @var int
     */
    public $cachedReadTokens;

    // 缓存写入 token；口径未知时不返回
    /**
     * @example undefined
     * @var int
     */
    public $cachedWriteTokens;

}
