<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\ATO\Models;

use AlibabaCloud\Tea\Model;

class RentalSignSchemeCreateRequest extends Model {
    protected $_name = [
        'depositType' => 'deposit_type',
        'preauthAmount' => 'preauth_amount',
        'withholdQuota' => 'withhold_quota',
        'signedOverdueMinutes' => 'signed_overdue_minutes',
        'creditReduceAmount' => 'credit_reduce_amount',
    ];
    public function validate() {
        Model::validateRequired('signedOverdueMinutes', $this->signedOverdueMinutes, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->depositType) {
            $res['deposit_type'] = $this->depositType;
        }
        if (null !== $this->preauthAmount) {
            $res['preauth_amount'] = $this->preauthAmount;
        }
        if (null !== $this->withholdQuota) {
            $res['withhold_quota'] = $this->withholdQuota;
        }
        if (null !== $this->signedOverdueMinutes) {
            $res['signed_overdue_minutes'] = $this->signedOverdueMinutes;
        }
        if (null !== $this->creditReduceAmount) {
            $res['credit_reduce_amount'] = $this->creditReduceAmount;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return RentalSignSchemeCreateRequest
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['deposit_type'])){
            $model->depositType = $map['deposit_type'];
        }
        if(isset($map['preauth_amount'])){
            $model->preauthAmount = $map['preauth_amount'];
        }
        if(isset($map['withhold_quota'])){
            $model->withholdQuota = $map['withhold_quota'];
        }
        if(isset($map['signed_overdue_minutes'])){
            $model->signedOverdueMinutes = $map['signed_overdue_minutes'];
        }
        if(isset($map['credit_reduce_amount'])){
            $model->creditReduceAmount = $map['credit_reduce_amount'];
        }
        return $model;
    }
    // 押金方案，见 DepositTypeEnum；须与信用减免、预授权申请额归一结果一致
    /**
     * @example FREE_WITH_PREAUTH
     * @var string
     */
    public $depositType;

    // 预授权申请冻结额（分）。仅预授权=depositAmount；免押&预授权满足 0 < preauthAmount ≤ depositAmount；仅免押=0
    /**
     * @example 20000
     * @var int
     */
    public $preauthAmount;

    // 代扣协议额度（分），所有含信用减免的方案必须等于 creditReduceAmount；仅预授权=0
    /**
     * @example 30000
     * @var int
     */
    public $withholdQuota;

    // 签约后允许的超期时长（分钟），必填，大于 0，最大 4320；签约完成时随订单域 signed 透传，用于订单侧计算关单时间
    /**
     * @example 4320
     * @var int
     */
    public $signedOverdueMinutes;

    // 信用减免金额（分）。仅免押=depositAmount，仅预授权=0，免押&预授权 ∈ (0, depositAmount)
    /**
     * @example 20000
     * @var int
     */
    public $creditReduceAmount;

}
