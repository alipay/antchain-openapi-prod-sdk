<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\IOTAGENT\Models;

use AlibabaCloud\Tea\Model;

class ExpertCatalogItem extends Model {
    protected $_name = [
        'expertId' => 'expert_id',
        'name' => 'name',
        'description' => 'description',
    ];
    public function validate() {
        Model::validateRequired('expertId', $this->expertId, true);
        Model::validateRequired('name', $this->name, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->expertId) {
            $res['expert_id'] = $this->expertId;
        }
        if (null !== $this->name) {
            $res['name'] = $this->name;
        }
        if (null !== $this->description) {
            $res['description'] = $this->description;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return ExpertCatalogItem
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['expert_id'])){
            $model->expertId = $map['expert_id'];
        }
        if(isset($map['name'])){
            $model->name = $map['name'];
        }
        if(isset($map['description'])){
            $model->description = $map['description'];
        }
        return $model;
    }
    // 专家ID
    /**
     * @example expert_xxxxxxxx
     * @var string
     */
    public $expertId;

    // 专家名称
    /**
     * @example 客服专家
     * @var string
     */
    public $name;

    // 专家说明
    /**
     * @example 
     * @var string
     */
    public $description;

}
