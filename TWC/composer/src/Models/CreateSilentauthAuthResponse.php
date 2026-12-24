<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\TWC\Models;

use AlibabaCloud\Tea\Model;

class CreateSilentauthAuthResponse extends Model {
    protected $_name = [
        'reqMsgId' => 'req_msg_id',
        'resultCode' => 'result_code',
        'resultMsg' => 'result_msg',
        'authId' => 'auth_id',
        'authorizedWay' => 'authorized_way',
        'signUrl' => 'sign_url',
        'fileUrl' => 'file_url',
        'merchantName' => 'merchant_name',
        'merchantId' => 'merchant_id',
        'organizationId' => 'organization_id',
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
        if (null !== $this->authId) {
            $res['auth_id'] = $this->authId;
        }
        if (null !== $this->authorizedWay) {
            $res['authorized_way'] = $this->authorizedWay;
        }
        if (null !== $this->signUrl) {
            $res['sign_url'] = $this->signUrl;
        }
        if (null !== $this->fileUrl) {
            $res['file_url'] = $this->fileUrl;
        }
        if (null !== $this->merchantName) {
            $res['merchant_name'] = $this->merchantName;
        }
        if (null !== $this->merchantId) {
            $res['merchant_id'] = $this->merchantId;
        }
        if (null !== $this->organizationId) {
            $res['organization_id'] = $this->organizationId;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return CreateSilentauthAuthResponse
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
        if(isset($map['auth_id'])){
            $model->authId = $map['auth_id'];
        }
        if(isset($map['authorized_way'])){
            $model->authorizedWay = $map['authorized_way'];
        }
        if(isset($map['sign_url'])){
            $model->signUrl = $map['sign_url'];
        }
        if(isset($map['file_url'])){
            $model->fileUrl = $map['file_url'];
        }
        if(isset($map['merchant_name'])){
            $model->merchantName = $map['merchant_name'];
        }
        if(isset($map['merchant_id'])){
            $model->merchantId = $map['merchant_id'];
        }
        if(isset($map['organization_id'])){
            $model->organizationId = $map['organization_id'];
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

    // 授权流程ID
    /**
     * @var string
     */
    public $authId;

    // 授权方式：ONLINE、OFFLINE
    /**
     * @var string
     */
    public $authorizedWay;

    // 签署链接，仅 ONLINE 返回
    /**
     * @var string
     */
    public $signUrl;

    // 授权资料下载地址，仅 OFFLINE 返回
    /**
     * @var string
     */
    public $fileUrl;

    // 企业名对应入参字段name
    /**
     * @var string
     */
    public $merchantName;

    // 企业统一社会信用代码对应入参字段id_number
    /**
     * @var string
     */
    public $merchantId;

    // 机构号
    /**
     * @var string
     */
    public $organizationId;

}
