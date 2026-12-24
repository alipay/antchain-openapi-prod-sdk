<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\ATO\Models;

use AlibabaCloud\Tea\Model;

class InitSilentauthRealnameResponse extends Model {
    protected $_name = [
        'reqMsgId' => 'req_msg_id',
        'resultCode' => 'result_code',
        'resultMsg' => 'result_msg',
        'userFlowId' => 'user_flow_id',
        'originalUrl' => 'original_url',
        'merchantId' => 'merchant_id',
        'merchantName' => 'merchant_name',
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
        if (null !== $this->userFlowId) {
            $res['user_flow_id'] = $this->userFlowId;
        }
        if (null !== $this->originalUrl) {
            $res['original_url'] = $this->originalUrl;
        }
        if (null !== $this->merchantId) {
            $res['merchant_id'] = $this->merchantId;
        }
        if (null !== $this->merchantName) {
            $res['merchant_name'] = $this->merchantName;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return InitSilentauthRealnameResponse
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
        if(isset($map['user_flow_id'])){
            $model->userFlowId = $map['user_flow_id'];
        }
        if(isset($map['original_url'])){
            $model->originalUrl = $map['original_url'];
        }
        if(isset($map['merchant_id'])){
            $model->merchantId = $map['merchant_id'];
        }
        if(isset($map['merchant_name'])){
            $model->merchantName = $map['merchant_name'];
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

    // 实名认证流程ID，线下授权发起时作为 user_flowid 传入
    /**
     * @var string
     */
    public $userFlowId;

    // 支付宝刷脸认证链接，23小时内有效
    /**
     * @var string
     */
    public $originalUrl;

    // 统一社会信用代码
    /**
     * @var string
     */
    public $merchantId;

    // 企业名
    /**
     * @var string
     */
    public $merchantName;

}
