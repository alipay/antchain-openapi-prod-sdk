<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\IOTAGENT\Models;

use AlibabaCloud\Tea\Model;

class OpenApiExpertItem extends Model {
    protected $_name = [
        'expertId' => 'expert_id',
        'name' => 'name',
        'description' => 'description',
        'revision' => 'revision',
        'enabled' => 'enabled',
        'availability' => 'availability',
    ];
    public function validate() {
        Model::validateRequired('expertId', $this->expertId, true);
        Model::validateRequired('name', $this->name, true);
        Model::validateRequired('description', $this->description, true);
        Model::validateRequired('revision', $this->revision, true);
        Model::validateRequired('enabled', $this->enabled, true);
        Model::validateRequired('availability', $this->availability, true);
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
        if (null !== $this->revision) {
            $res['revision'] = $this->revision;
        }
        if (null !== $this->enabled) {
            $res['enabled'] = $this->enabled;
        }
        if (null !== $this->availability) {
            $res['availability'] = $this->availability;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return OpenApiExpertItem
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
        if(isset($map['revision'])){
            $model->revision = $map['revision'];
        }
        if(isset($map['enabled'])){
            $model->enabled = $map['enabled'];
        }
        if(isset($map['availability'])){
            $model->availability = $map['availability'];
        }
        return $model;
    }
    // 专家插件ID，即 ai_plugin.plugin_id，客户端按不透明字符串透传
    /**
     * @example computer-use
     * @var string
     */
    public $expertId;

    // 专家名称
    /**
     * @example 电脑操作专家
     * @var string
     */
    public $name;

    // 专家说明
    /**
     * @example 使用已授权的客户端工具检查页面
     * @var string
     */
    public $description;

    // 乐观修订号，从1开始
    /**
     * @example 1
     * @var string
     */
    public $revision;

    // 是否可召唤
    /**
     * @example true
     * @var bool
     */
    public $enabled;

    // 依赖状态：READY/DISABLED/DEPENDENCY_UNAVAILABLE
    /**
     * @example READY
     * @var string
     */
    public $availability;

}
