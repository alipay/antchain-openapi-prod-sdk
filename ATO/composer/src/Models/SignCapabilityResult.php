<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\ATO\Models;

use AlibabaCloud\Tea\Model;

class SignCapabilityResult extends Model {
    protected $_name = [
        'capability' => 'capability',
        'status' => 'status',
        'failCode' => 'fail_code',
        'failMsg' => 'fail_msg',
    ];
    public function validate() {}
    public function toMap() {
        $res = [];
        if (null !== $this->capability) {
            $res['capability'] = $this->capability;
        }
        if (null !== $this->status) {
            $res['status'] = $this->status;
        }
        if (null !== $this->failCode) {
            $res['fail_code'] = $this->failCode;
        }
        if (null !== $this->failMsg) {
            $res['fail_msg'] = $this->failMsg;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return SignCapabilityResult
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['capability'])){
            $model->capability = $map['capability'];
        }
        if(isset($map['status'])){
            $model->status = $map['status'];
        }
        if(isset($map['fail_code'])){
            $model->failCode = $map['fail_code'];
        }
        if(isset($map['fail_msg'])){
            $model->failMsg = $map['fail_msg'];
        }
        return $model;
    }
    // 能力：PREAUTH / WITHHOLD / CONTRACT
    /**
     * @example PREAUTH
     * @var string
     */
    public $capability;

    // 能力状态,● NOT_NEEDED：方案不需要该能力（如仅预授权方案的代扣、未开启合同的方案）
    // ● NOT_STARTED：方案需要但尚未发起
    // ● PENDING：已发起，结果未知，等待回执或回查
    // ● SUCCESS：该能力签约成功
    // ● FAIL：业务拒签或失败，本签约单内不可重试
    // ● CANCELLED：已取消，不再参与判定
    /**
     * @example NOT_NEEDED
     * @var string
     */
    public $status;

    // status=FAIL 时的失败码，见后文说明
    /**
     * @example 错误码
     * @var string
     */
    public $failCode;

    // status=FAIL 时的失败描述
    /**
     * @example 失败信息
     * @var string
     */
    public $failMsg;

}
