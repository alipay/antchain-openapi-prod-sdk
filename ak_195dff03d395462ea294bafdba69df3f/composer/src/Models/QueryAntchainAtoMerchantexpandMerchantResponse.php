<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\Ak_195dff03d395462ea294bafdba69df3f\Models;

use AlibabaCloud\Tea\Model;

class QueryAntchainAtoMerchantexpandMerchantResponse extends Model {
    protected $_name = [
        'reqMsgId' => 'req_msg_id',
        'resultCode' => 'result_code',
        'resultMsg' => 'result_msg',
        'enrollmentStatus' => 'enrollment_status',
        'failReason' => 'fail_reason',
        'pendingEventLink' => 'pending_event_link',
        'subMerchantId' => 'sub_merchant_id',
        'productService' => 'product_service',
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
        if (null !== $this->enrollmentStatus) {
            $res['enrollment_status'] = $this->enrollmentStatus;
        }
        if (null !== $this->failReason) {
            $res['fail_reason'] = $this->failReason;
        }
        if (null !== $this->pendingEventLink) {
            $res['pending_event_link'] = $this->pendingEventLink;
        }
        if (null !== $this->subMerchantId) {
            $res['sub_merchant_id'] = $this->subMerchantId;
        }
        if (null !== $this->productService) {
            $res['product_service'] = $this->productService;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return QueryAntchainAtoMerchantexpandMerchantResponse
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
        if(isset($map['enrollment_status'])){
            $model->enrollmentStatus = $map['enrollment_status'];
        }
        if(isset($map['fail_reason'])){
            $model->failReason = $map['fail_reason'];
        }
        if(isset($map['pending_event_link'])){
            $model->pendingEventLink = $map['pending_event_link'];
        }
        if(isset($map['sub_merchant_id'])){
            $model->subMerchantId = $map['sub_merchant_id'];
        }
        if(isset($map['product_service'])){
            $model->productService = $map['product_service'];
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

    // 商户入驻状态
    // INIT 入驻中
    // SUCCESS 入驻成功
    // FAIL 入驻失败
    // MERCHANT_CONFIRM 待商户B站确认
    // SUB_MERCHANT_CREDIT 二级户商户签约中
    /**
     * @var string
     */
    public $enrollmentStatus;

    // 入驻失败原因
    /**
     * @var string
     */
    public $failReason;

    // 商户进件流程待办事件跳转链接
    /**
     * @var string
     */
    public $pendingEventLink;

    // 京东进件成功二级商户id
    /**
     * @var string
     */
    public $subMerchantId;

    // 京东支付类型
    // PROTOCOL_PAY	协议支付
    // AGGREGATE_PAY	聚合支付
    /**
     * @var string
     */
    public $productService;

}
