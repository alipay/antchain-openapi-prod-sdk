<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\ATO\Models;

use AlibabaCloud\Tea\Model;

class QueryRentalPayResponse extends Model {
    protected $_name = [
        'reqMsgId' => 'req_msg_id',
        'resultCode' => 'result_code',
        'resultMsg' => 'result_msg',
        'requestNo' => 'request_no',
        'status' => 'status',
        'amount' => 'amount',
        'realPayAmount' => 'real_pay_amount',
        'realReceiptAmount' => 'real_receipt_amount',
        'payFinish' => 'pay_finish',
        'failReason' => 'fail_reason',
        'payOrderNo' => 'pay_order_no',
        'payTradeNo' => 'pay_trade_no',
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
        if (null !== $this->requestNo) {
            $res['request_no'] = $this->requestNo;
        }
        if (null !== $this->status) {
            $res['status'] = $this->status;
        }
        if (null !== $this->amount) {
            $res['amount'] = $this->amount;
        }
        if (null !== $this->realPayAmount) {
            $res['real_pay_amount'] = $this->realPayAmount;
        }
        if (null !== $this->realReceiptAmount) {
            $res['real_receipt_amount'] = $this->realReceiptAmount;
        }
        if (null !== $this->payFinish) {
            $res['pay_finish'] = $this->payFinish;
        }
        if (null !== $this->failReason) {
            $res['fail_reason'] = $this->failReason;
        }
        if (null !== $this->payOrderNo) {
            $res['pay_order_no'] = $this->payOrderNo;
        }
        if (null !== $this->payTradeNo) {
            $res['pay_trade_no'] = $this->payTradeNo;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return QueryRentalPayResponse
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
        if(isset($map['request_no'])){
            $model->requestNo = $map['request_no'];
        }
        if(isset($map['status'])){
            $model->status = $map['status'];
        }
        if(isset($map['amount'])){
            $model->amount = $map['amount'];
        }
        if(isset($map['real_pay_amount'])){
            $model->realPayAmount = $map['real_pay_amount'];
        }
        if(isset($map['real_receipt_amount'])){
            $model->realReceiptAmount = $map['real_receipt_amount'];
        }
        if(isset($map['pay_finish'])){
            $model->payFinish = $map['pay_finish'];
        }
        if(isset($map['fail_reason'])){
            $model->failReason = $map['fail_reason'];
        }
        if(isset($map['pay_order_no'])){
            $model->payOrderNo = $map['pay_order_no'];
        }
        if(isset($map['pay_trade_no'])){
            $model->payTradeNo = $map['pay_trade_no'];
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

    // 商家扣款请求号(回显)
    /**
     * @var string
     */
    public $requestNo;

    // 交易状态:INIT 待扣款 / SUBMITTED 已提交 / FAILED 扣款失败/ SUCCESS 扣款成功
    /**
     * @var string
     */
    public $status;

    // 扣款金额(分)
    /**
     * @var int
     */
    public $amount;

    // 实付金额(分),成功时存在
    /**
     * @var int
     */
    public $realPayAmount;

    // 实收金额(分),成功时存在
    /**
     * @var int
     */
    public $realReceiptAmount;

    // 代扣完成时间,成功时存在
    /**
     * @var string
     */
    public $payFinish;

    // 扣款失败原因(失败时)
    /**
     * @var string
     */
    public $failReason;

    // 我方流水号
    /**
     * @var string
     */
    public $payOrderNo;

    // 支付宝交易流水号
    /**
     * @var string
     */
    public $payTradeNo;

}
