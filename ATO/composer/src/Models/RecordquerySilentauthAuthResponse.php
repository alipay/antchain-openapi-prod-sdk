<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\ATO\Models;

use AlibabaCloud\Tea\Model;

class RecordquerySilentauthAuthResponse extends Model {
    protected $_name = [
        'reqMsgId' => 'req_msg_id',
        'resultCode' => 'result_code',
        'resultMsg' => 'result_msg',
        'merchantId' => 'merchant_id',
        'merchantName' => 'merchant_name',
        'startTime' => 'start_time',
        'endTime' => 'end_time',
        'status' => 'status',
        'failReason' => 'fail_reason',
        'fileUrl' => 'file_url',
        'signUrl' => 'sign_url',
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
        if (null !== $this->merchantId) {
            $res['merchant_id'] = $this->merchantId;
        }
        if (null !== $this->merchantName) {
            $res['merchant_name'] = $this->merchantName;
        }
        if (null !== $this->startTime) {
            $res['start_time'] = $this->startTime;
        }
        if (null !== $this->endTime) {
            $res['end_time'] = $this->endTime;
        }
        if (null !== $this->status) {
            $res['status'] = $this->status;
        }
        if (null !== $this->failReason) {
            $res['fail_reason'] = $this->failReason;
        }
        if (null !== $this->fileUrl) {
            $res['file_url'] = $this->fileUrl;
        }
        if (null !== $this->signUrl) {
            $res['sign_url'] = $this->signUrl;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return RecordquerySilentauthAuthResponse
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
        if(isset($map['merchant_id'])){
            $model->merchantId = $map['merchant_id'];
        }
        if(isset($map['merchant_name'])){
            $model->merchantName = $map['merchant_name'];
        }
        if(isset($map['start_time'])){
            $model->startTime = $map['start_time'];
        }
        if(isset($map['end_time'])){
            $model->endTime = $map['end_time'];
        }
        if(isset($map['status'])){
            $model->status = $map['status'];
        }
        if(isset($map['fail_reason'])){
            $model->failReason = $map['fail_reason'];
        }
        if(isset($map['file_url'])){
            $model->fileUrl = $map['file_url'];
        }
        if(isset($map['sign_url'])){
            $model->signUrl = $map['sign_url'];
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

    // 企业统一社会信用代码
    /**
     * @var string
     */
    public $merchantId;

    // 企业名称，须与工商登记一致
    /**
     * @var string
     */
    public $merchantName;

    // 授权生效时间（yyyy-mm-dd）
    /**
     * @var string
     */
    public $startTime;

    // 授权失效时间（yyyy-mm-dd）
    /**
     * @var string
     */
    public $endTime;

    // 授权状态：1 进行中、2 授权成功、3 授权失败、4 取消授权
    /**
     * @var string
     */
    public $status;

    // 授权失败原因，status 为 3 时返回
    /**
     * @var string
     */
    public $failReason;

    // 授权资料下载地址
    // 授权类型为OFFLINE且状态=1时
    /**
     * @var string
     */
    public $fileUrl;

    // 授权流程签署链接，链接90天内有效
    // 授权状态为ONLINE且status=1时
    /**
     * @var string
     */
    public $signUrl;

}
