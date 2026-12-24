<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\ATO\Models;

use AlibabaCloud\Tea\Model;

class SignCapabilityItem extends Model {
    protected $_name = [
        'capabilityCode' => 'capability_code',
        'enabled' => 'enabled',
    ];
    public function validate() {
        Model::validateRequired('capabilityCode', $this->capabilityCode, true);
        Model::validateRequired('enabled', $this->enabled, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->capabilityCode) {
            $res['capability_code'] = $this->capabilityCode;
        }
        if (null !== $this->enabled) {
            $res['enabled'] = $this->enabled;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return SignCapabilityItem
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['capability_code'])){
            $model->capabilityCode = $map['capability_code'];
        }
        if(isset($map['enabled'])){
            $model->enabled = $map['enabled'];
        }
        return $model;
    }
    // 能力编码
    /**
     * @example IDENTITY_MATCH
     * @var string
     */
    public $capabilityCode;

    // 是否开启
    /**
     * @example true
     * @var bool
     */
    public $enabled;

}
