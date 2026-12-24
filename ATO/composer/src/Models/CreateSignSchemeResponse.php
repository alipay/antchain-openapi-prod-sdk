<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\ATO\Models;

use AlibabaCloud\Tea\Model;

class CreateSignSchemeResponse extends Model {
    protected $_name = [
        'reqMsgId' => 'req_msg_id',
        'resultCode' => 'result_code',
        'resultMsg' => 'result_msg',
        'signNo' => 'sign_no',
        'status' => 'status',
        'depositType' => 'deposit_type',
        'creditReduceAmount' => 'credit_reduce_amount',
        'needPreauth' => 'need_preauth',
        'needWithhold' => 'need_withhold',
        'needContract' => 'need_contract',
        'scene' => 'scene',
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
        if (null !== $this->signNo) {
            $res['sign_no'] = $this->signNo;
        }
        if (null !== $this->status) {
            $res['status'] = $this->status;
        }
        if (null !== $this->depositType) {
            $res['deposit_type'] = $this->depositType;
        }
        if (null !== $this->creditReduceAmount) {
            $res['credit_reduce_amount'] = $this->creditReduceAmount;
        }
        if (null !== $this->needPreauth) {
            $res['need_preauth'] = $this->needPreauth;
        }
        if (null !== $this->needWithhold) {
            $res['need_withhold'] = $this->needWithhold;
        }
        if (null !== $this->needContract) {
            $res['need_contract'] = $this->needContract;
        }
        if (null !== $this->scene) {
            $res['scene'] = $this->scene;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return CreateSignSchemeResponse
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
        if(isset($map['sign_no'])){
            $model->signNo = $map['sign_no'];
        }
        if(isset($map['status'])){
            $model->status = $map['status'];
        }
        if(isset($map['deposit_type'])){
            $model->depositType = $map['deposit_type'];
        }
        if(isset($map['credit_reduce_amount'])){
            $model->creditReduceAmount = $map['credit_reduce_amount'];
        }
        if(isset($map['need_preauth'])){
            $model->needPreauth = $map['need_preauth'];
        }
        if(isset($map['need_withhold'])){
            $model->needWithhold = $map['need_withhold'];
        }
        if(isset($map['need_contract'])){
            $model->needContract = $map['need_contract'];
        }
        if(isset($map['scene'])){
            $model->scene = $map['scene'];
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

    // 签约单号，供对账与排查；后续改方案、发起、查询均以 order_id 定位
    /**
     * @var string
     */
    public $signNo;

    // 签约单状态；创建成功后为 INIT，重复建单回显当前实际状态
    /**
     * @var string
     */
    public $status;

    // 落库的押金方案,DEPOSIT_FREE（仅免押）/ PREAUTH_ONLY（仅预授权）/ FREE_WITH_PREAUTH（免押&预授权）
    /**
     * @var string
     */
    public $depositType;

    // 落库的信用减免金额（分），供确认页与合同展示
    /**
     * @var int
     */
    public $creditReduceAmount;

    // 动作集：是否需要预授权冻结（INIT 阶段由改方案重算，发起后不可变）
    /**
     * @var bool
     */
    public $needPreauth;

    // 动作集：是否需要代扣签约（含信用减免的方案为 true）
    /**
     * @var bool
     */
    public $needWithhold;

    // 动作集：是否需要合同签署（由订单进件时的 contractEnabled 决定，不由本接口修改）
    /**
     * @var bool
     */
    public $needContract;

    // 签约场景: RENTAL（短租）
    /**
     * @var string
     */
    public $scene;

}
