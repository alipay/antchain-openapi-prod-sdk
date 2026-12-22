<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\CREATIVERENDER\Models;

use AlibabaCloud\Tea\Model;

class InitAntcloudMarketingagentCreativeChunkResponse extends Model {
    protected $_name = [
        'reqMsgId' => 'req_msg_id',
        'resultCode' => 'result_code',
        'resultMsg' => 'result_msg',
        'uploadedIndices' => 'uploaded_indices',
        'uploadId' => 'upload_id',
        'chunkSize' => 'chunk_size',
        'totalChunks' => 'total_chunks',
        'status' => 'status',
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
        if (null !== $this->uploadedIndices) {
            $res['uploaded_indices'] = $this->uploadedIndices;
        }
        if (null !== $this->uploadId) {
            $res['upload_id'] = $this->uploadId;
        }
        if (null !== $this->chunkSize) {
            $res['chunk_size'] = $this->chunkSize;
        }
        if (null !== $this->totalChunks) {
            $res['total_chunks'] = $this->totalChunks;
        }
        if (null !== $this->status) {
            $res['status'] = $this->status;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return InitAntcloudMarketingagentCreativeChunkResponse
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
        if(isset($map['uploaded_indices'])){
            if(!empty($map['uploaded_indices'])){
                $model->uploadedIndices = $map['uploaded_indices'];
            }
        }
        if(isset($map['upload_id'])){
            $model->uploadId = $map['upload_id'];
        }
        if(isset($map['chunk_size'])){
            $model->chunkSize = $map['chunk_size'];
        }
        if(isset($map['total_chunks'])){
            $model->totalChunks = $map['total_chunks'];
        }
        if(isset($map['status'])){
            $model->status = $map['status'];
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

    // 已上传分片序号列表（从0开始）
    /**
     * @var int[]
     */
    public $uploadedIndices;

    // 分片上传会话ID
    /**
     * @var string
     */
    public $uploadId;

    // 每片字节数（默认8MiB）
    /**
     * @var int
     */
    public $chunkSize;

    // 总分片数
    /**
     * @var int
     */
    public $totalChunks;

    // 会话状态：ACTIVE/COMPLETED/EXPIRED
    /**
     * @var string
     */
    public $status;

}
