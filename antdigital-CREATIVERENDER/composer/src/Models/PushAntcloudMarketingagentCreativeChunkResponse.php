<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\CREATIVERENDER\Models;

use AlibabaCloud\Tea\Model;

class PushAntcloudMarketingagentCreativeChunkResponse extends Model {
    protected $_name = [
        'reqMsgId' => 'req_msg_id',
        'resultCode' => 'result_code',
        'resultMsg' => 'result_msg',
        'receivedChunks' => 'received_chunks',
        'totalChunks' => 'total_chunks',
    ];
    public function validate() {}
    public function toMap() {
        $res = [];
        if (null !== $this->reqMsgId) {
            $res['req_msg_id'] = $this->reqMsgId;
        }
        if (null !== $this->resultCode) {
            $res['result_code'] = $this->resultCode;
        }
        if (null !== $this->resultMsg) {
            $res['result_msg'] = $this->resultMsg;
        }
        if (null !== $this->receivedChunks) {
            $res['received_chunks'] = $this->receivedChunks;
        }
        if (null !== $this->totalChunks) {
            $res['total_chunks'] = $this->totalChunks;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return PushAntcloudMarketingagentCreativeChunkResponse
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['req_msg_id'])){
            $model->reqMsgId = $map['req_msg_id'];
        }
        if(isset($map['result_code'])){
            $model->resultCode = $map['result_code'];
        }
        if(isset($map['result_msg'])){
            $model->resultMsg = $map['result_msg'];
        }
        if(isset($map['received_chunks'])){
            $model->receivedChunks = $map['received_chunks'];
        }
        if(isset($map['total_chunks'])){
            $model->totalChunks = $map['total_chunks'];
        }
        return $model;
    }
    // 请求唯一ID，用于链路跟踪和问题排查
    /**
     * @var string
     */
    public $reqMsgId;

    // 结果码，一般OK表示调用成功
    /**
     * @var string
     */
    public $resultCode;

    // 异常信息的文本描述
    /**
     * @var string
     */
    public $resultMsg;

    // 已接收分片数
    /**
     * @var int
     */
    public $receivedChunks;

    // 总分片数
    /**
     * @var int
     */
    public $totalChunks;

}
