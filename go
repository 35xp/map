from ursina import *
from ursina.prefabs.first_person_controller \
  import FirstPersonController

app = Ursina()
player = FirstPersonController()
ground = Entity(
  model='plane',
  texture='grass',
  collider='mesh',
  scale=(100,1,100)
)
robot = FrameAnimation3d(
  'assets/robot_1.obj',
  position=(2,0,2),
  fps=18,
  scale=0.015,
  color=color.white66
)
Sky()
app.run()
