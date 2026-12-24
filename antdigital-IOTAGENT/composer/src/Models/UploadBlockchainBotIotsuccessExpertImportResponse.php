<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\IOTAGENT\Models;

use AlibabaCloud\Tea\Model;

class UploadBlockchainBotIotsuccessExpertImportResponse extends Model {
    protected $_name = [
        'reqMsgId' => 'req_msg_id',
        'resultCode' => 'result_code',
        'resultMsg' => 'result_msg',
        'uploadId' => 'upload_id',
        'uploadUrl' => 'upload_url',
        'expiresAt' => 'expires_at',
    ];
    public function validate() {
        Model::validateRequired('uploadId', $this->uploadId, true);
        Model::validateRequired('uploadUrl', $this->uploadUrl, true);
        Model::validateRequired('expiresAt', $this->expiresAt, true);
    }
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
        if (null !== $this->uploadId) {
            $res['upload_id'] = $this->uploadId;
        }
        if (null !== $this->uploadUrl) {
            $res['upload_url'] = $this->uploadUrl;
        }
        if (null !== $this->expiresAt) {
            $res['expires_at'] = $this->expiresAt;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return UploadBlockchainBotIotsuccessExpertImportResponse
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
        if(isset($map['upload_id'])){
            $model->uploadId = $map['upload_id'];
        }
        if(isset($map['upload_url'])){
            $model->uploadUrl = $map['upload_url'];
        }
        if(isset($map['expires_at'])){
            $model->expiresAt = $map['expires_at'];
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

    // 上传标识
    /**
     * @var string
     */
    public $uploadId;

    // 短期上传地址，只允许写入指定临时对象
    /**
     * @var string
     */
    public $uploadUrl;

    // 地址过期时间（毫秒时间戳字符串）
    /**
     * @var string
     */
    public $expiresAt;

}
