<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\IOTAGENT\Models;

use AlibabaCloud\Tea\Model;

use AntChain\IOTAGENT\Models\TurnUsageTotal;

class TurnUsageBillingItem extends Model {
    protected $_name = [
        'billingItemId' => 'billing_item_id',
        'model' => 'model',
        'totalUsage' => 'total_usage',
    ];
    public function validate() {
        Model::validateRequired('billingItemId', $this->billingItemId, true);
        Model::validateRequired('totalUsage', $this->totalUsage, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->billingItemId) {
            $res['billing_item_id'] = $this->billingItemId;
        }
        if (null !== $this->model) {
            $res['model'] = $this->model;
        }
        if (null !== $this->totalUsage) {
            $res['total_usage'] = null !== $this->totalUsage ? $this->totalUsage->toMap() : null;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return TurnUsageBillingItem
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['billing_item_id'])){
            $model->billingItemId = $map['billing_item_id'];
        }
        if(isset($map['model'])){
            $model->model = $map['model'];
        }
        if(isset($map['total_usage'])){
            $model->totalUsage = TurnUsageTotal::fromMap($map['total_usage']);
        }
        return $model;
    }
    // 计费项标识
    /**
     * @example undefined
     * @var string
     */
    public $billingItemId;

    // 模型名
    /**
     * @example undefined
     * @var string
     */
    public $model;

    // 该组汇总
    /**
     * @example undefined
     * @var TurnUsageTotal
     */
    public $totalUsage;

}
