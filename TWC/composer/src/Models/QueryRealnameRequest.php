<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\TWC\Models;

use AlibabaCloud\Tea\Model;

class QueryRealnameRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'productInstanceId' => 'product_instance_id',
        'flowId' => 'flow_id',
        'srcTenantId' => 'src_tenant_id',
        'srcMerchantId' => 'src_merchant_id',
    ];
    public function validate() {
        Model::validateRequired('flowId', $this->flowId, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->authToken) {
            $res['auth_token'] = $this->authToken;
        }
        if (null !== $this->productInstanceId) {
            $res['product_instance_id'] = $this->productInstanceId;
        }
        if (null !== $this->flowId) {
            $res['flow_id'] = $this->flowId;
        }
        if (null !== $this->srcTenantId) {
            $res['src_tenant_id'] = $this->srcTenantId;
        }
        if (null !== $this->srcMerchantId) {
            $res['src_merchant_id'] = $this->srcMerchantId;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return QueryRealnameRequest
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['auth_token'])){
            $model->authToken = $map['auth_token'];
        }
        if(isset($map['product_instance_id'])){
            $model->productInstanceId = $map['product_instance_id'];
        }
        if(isset($map['flow_id'])){
            $model->flowId = $map['flow_id'];
        }
        if(isset($map['src_tenant_id'])){
            $model->srcTenantId = $map['src_tenant_id'];
        }
        if(isset($map['src_merchant_id'])){
            $model->srcMerchantId = $map['src_merchant_id'];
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

    // 实名认证流程ID
    /**
     * @var string
     */
    public $flowId;

    // 来源租户ID，归属校验
    /**
     * @var string
     */
    public $srcTenantId;

    // 来源商户统一社会信用代码，归属校验
    /**
     * @var string
     */
    public $srcMerchantId;

}
