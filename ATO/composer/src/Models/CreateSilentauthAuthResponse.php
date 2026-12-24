<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\ATO\Models;

use AlibabaCloud\Tea\Model;

class CreateSilentauthAuthResponse extends Model {
    protected $_name = [
        'reqMsgId' => 'req_msg_id',
        'resultCode' => 'result_code',
        'resultMsg' => 'result_msg',
        'authId' => 'auth_id',
        'authorizedWay' => 'authorized_way',
        'merchantId' => 'merchant_id',
        'merchantName' => 'merchant_name',
        'signUrl' => 'sign_url',
        'fileUrl' => 'file_url',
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
        if (null !== $this->merchantId) {
            $res['merchant_id'] = $this->merchantId;
        }
        if (null !== $this->merchantName) {
            $res['merchant_name'] = $this->merchantName;
        }
        if (null !== $this->signUrl) {
            $res['sign_url'] = $this->signUrl;
        }
        if (null !== $this->fileUrl) {
            $res['file_url'] = $this->fileUrl;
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
        if(isset($map['merchant_id'])){
            $model->merchantId = $map['merchant_id'];
        }
        if(isset($map['merchant_name'])){
            $model->merchantName = $map['merchant_name'];
        }
        if(isset($map['sign_url'])){
            $model->signUrl = $map['sign_url'];
        }
        if(isset($map['file_url'])){
            $model->fileUrl = $map['file_url'];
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

    // 授权流程ID，后续查询/回传的凭据
    /**
     * @var string
     */
    public $authId;

    // 本次授权方式
    /**
     * @var string
     */
    public $authorizedWay;

    // 企业统一社会信用代码
    /**
     * @var string
     */
    public $merchantId;

    // 企业名称
    /**
     * @var string
     */
    public $merchantName;

    // 授权书签署链接，90天内有效，仅ONLINE返回
    /**
     * @var string
     */
    public $signUrl;

    // 授权资料下载地址zip，60分钟内有效，仅OFFLINE返回
    /**
     * @var string
     */
    public $fileUrl;

}
