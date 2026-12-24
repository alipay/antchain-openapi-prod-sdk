<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\ATO\Models;

use AlibabaCloud\Tea\Model;

class RentalRiskStrategy extends Model {
    protected $_name = [
        'minScore' => 'min_score',
        'maxScore' => 'max_score',
        'freeDepositType' => 'free_deposit_type',
        'freeDepositValue' => 'free_deposit_value',
        'action' => 'action',
        'riskRank' => 'risk_rank',
    ];
    public function validate() {
        Model::validateRequired('minScore', $this->minScore, true);
        Model::validateRequired('maxScore', $this->maxScore, true);
        Model::validateRequired('action', $this->action, true);
        Model::validateRequired('riskRank', $this->riskRank, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->minScore) {
            $res['min_score'] = $this->minScore;
        }
        if (null !== $this->maxScore) {
            $res['max_score'] = $this->maxScore;
        }
        if (null !== $this->freeDepositType) {
            $res['free_deposit_type'] = $this->freeDepositType;
        }
        if (null !== $this->freeDepositValue) {
            $res['free_deposit_value'] = $this->freeDepositValue;
        }
        if (null !== $this->action) {
            $res['action'] = $this->action;
        }
        if (null !== $this->riskRank) {
            $res['risk_rank'] = $this->riskRank;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return RentalRiskStrategy
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['min_score'])){
            $model->minScore = $map['min_score'];
        }
        if(isset($map['max_score'])){
            $model->maxScore = $map['max_score'];
        }
        if(isset($map['free_deposit_type'])){
            $model->freeDepositType = $map['free_deposit_type'];
        }
        if(isset($map['free_deposit_value'])){
            $model->freeDepositValue = $map['free_deposit_value'];
        }
        if(isset($map['action'])){
            $model->action = $map['action'];
        }
        if(isset($map['risk_rank'])){
            $model->riskRank = $map['risk_rank'];
        }
        return $model;
    }
    // 最小分数
    /**
     * @example 0
     * @var int
     */
    public $minScore;

    // 最大分数
    /**
     * @example 20
     * @var int
     */
    public $maxScore;

    // RATIO（按比例）
    // FIXED（固定金额）
    // action==PASS 必填
    /**
     * @example RATIO
     * @var string
     */
    public $freeDepositType;

    // RATIO 时传 (0,100]，100表示100%，85表示85%；
    // FIXED 时传金额（分）；
    // action==PASS 必填
    /**
     * @example 85
     * @var int
     */
    public $freeDepositValue;

    // PASS
    // REJECT
    /**
     * @example PASS
     * @var string
     */
    public $action;

    // 风控区间
    /**
     * @example 1
     * @var int
     */
    public $riskRank;

}
