<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\ATO\Models;

use AlibabaCloud\Tea\Model;

use AntChain\ATO\Models\RentalRiskStrategy;

class ConfigRentalRiskstrategyRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'productInstanceId' => 'product_instance_id',
        'merchantId' => 'merchant_id',
        'rentalStrategyList' => 'rental_strategy_list',
    ];
    public function validate() {
        Model::validateRequired('merchantId', $this->merchantId, true);
        Model::validateRequired('rentalStrategyList', $this->rentalStrategyList, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->authToken) {
            $res['auth_token'] = $this->authToken;
        }
        if (null !== $this->productInstanceId) {
            $res['product_instance_id'] = $this->productInstanceId;
        }
        if (null !== $this->merchantId) {
            $res['merchant_id'] = $this->merchantId;
        }
        if (null !== $this->rentalStrategyList) {
            $res['rental_strategy_list'] = [];
            if(null !== $this->rentalStrategyList && is_array($this->rentalStrategyList)){
                $n = 0;
                foreach($this->rentalStrategyList as $item){
                    $res['rental_strategy_list'][$n++] = null !== $item ? $item->toMap() : $item;
                }
            }
        }
        return $res;
    }
    /**
     * @param array $map
     * @return ConfigRentalRiskstrategyRequest
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['auth_token'])){
            $model->authToken = $map['auth_token'];
        }
        if(isset($map['product_instance_id'])){
            $model->productInstanceId = $map['product_instance_id'];
        }
        if(isset($map['merchant_id'])){
            $model->merchantId = $map['merchant_id'];
        }
        if(isset($map['rental_strategy_list'])){
            if(!empty($map['rental_strategy_list'])){
                $model->rentalStrategyList = [];
                $n = 0;
                foreach($map['rental_strategy_list'] as $item) {
                    $model->rentalStrategyList[$n++] = null !== $item ? RentalRiskStrategy::fromMap($item) : $item;
                }
            }
        }
        return $model;
    }
    // OAuth模式下的授权token
    /**
     * @var string
     */
    public $authToken;

    /**
     * @var string
     */
    public $productInstanceId;

    // 商户社会统一信用代码
    /**
     * @var string
     */
    public $merchantId;

    // 短租风控策略
    /**
     * @var RentalRiskStrategy[]
     */
    public $rentalStrategyList;

}
