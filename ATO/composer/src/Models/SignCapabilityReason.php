<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\ATO\Models;

use AlibabaCloud\Tea\Model;

class SignCapabilityReason extends Model {
    protected $_name = [
        'capabilityCode' => 'capability_code',
        'reason' => 'reason',
    ];
    public function validate() {
        Model::validateRequired('capabilityCode', $this->capabilityCode, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->capabilityCode) {
            $res['capability_code'] = $this->capabilityCode;
        }
        if (null !== $this->reason) {
            $res['reason'] = $this->reason;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return SignCapabilityReason
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['capability_code'])){
            $model->capabilityCode = $map['capability_code'];
        }
        if(isset($map['reason'])){
            $model->reason = $map['reason'];
        }
        return $model;
    }
    // 能力编码
    /**
     * @example IDENTITY_MATCH
     * @var string
     */
    public $capabilityCode;

    // 命中原因，仅排查用
    /**
     * @example TENANT_WHITELIST
     * @var string
     */
    public $reason;

}
