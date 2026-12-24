<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\ATO\Models;

use AlibabaCloud\Tea\Model;

class QueryInnerLeadprefilterRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'productInstanceId' => 'product_instance_id',
        'tenantId' => 'tenant_id',
        'leadId' => 'lead_id',
        'leadType' => 'lead_type',
        'strategyId' => 'strategy_id',
        'traceId' => 'trace_id',
    ];
    public function validate() {
        Model::validateRequired('tenantId', $this->tenantId, true);
        Model::validateRequired('leadId', $this->leadId, true);
        Model::validateRequired('leadType', $this->leadType, true);
        Model::validateRequired('strategyId', $this->strategyId, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->authToken) {
            $res['auth_token'] = $this->authToken;
        }
        if (null !== $this->productInstanceId) {
            $res['product_instance_id'] = $this->productInstanceId;
        }
        if (null !== $this->tenantId) {
            $res['tenant_id'] = $this->tenantId;
        }
        if (null !== $this->leadId) {
            $res['lead_id'] = $this->leadId;
        }
        if (null !== $this->leadType) {
            $res['lead_type'] = $this->leadType;
        }
        if (null !== $this->strategyId) {
            $res['strategy_id'] = $this->strategyId;
        }
        if (null !== $this->traceId) {
            $res['trace_id'] = $this->traceId;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return QueryInnerLeadprefilterRequest
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['auth_token'])){
            $model->authToken = $map['auth_token'];
        }
        if(isset($map['product_instance_id'])){
            $model->productInstanceId = $map['product_instance_id'];
        }
        if(isset($map['tenant_id'])){
            $model->tenantId = $map['tenant_id'];
        }
        if(isset($map['lead_id'])){
            $model->leadId = $map['lead_id'];
        }
        if(isset($map['lead_type'])){
            $model->leadType = $map['lead_type'];
        }
        if(isset($map['strategy_id'])){
            $model->strategyId = $map['strategy_id'];
        }
        if(isset($map['trace_id'])){
            $model->traceId = $map['trace_id'];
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

    // 租户id
    /**
     * @var string
     */
    public $tenantId;

    // 咨询用户标识id
    /**
     * @var string
     */
    public $leadId;

    // 咨询用户标识id的类型例如：MOBILE_MD5/MOBILE_SHA256
    /**
     * @var string
     */
    public $leadType;

    // 策略id，对应平台上的策略id
    /**
     * @var string
     */
    public $strategyId;

    // 用于追踪排查问题
    /**
     * @var string
     */
    public $traceId;

}
